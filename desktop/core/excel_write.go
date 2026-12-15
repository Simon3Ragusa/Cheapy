package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"Cheapy/i18n"
)

// Writing a monthly statement: Summary (KPIs, totals per category, pie chart, weeks x categories),
// Week 1..N and Transactions, in the current language. Summary and the matrices use SUMIFS formulas on the
// Transactions sheet, so they stay right even if the user edits the transactions by hand in Excel.

// ErrFileLocked: the statement is open in Excel and cannot be overwritten.
var ErrFileLocked = errors.New("file locked")

type FileLocked struct{ Name string }

func (e FileLocked) Error() string { return i18n.T("err.file_locked", e.Name) }
func (e FileLocked) Unwrap() error { return ErrFileLocked }

var excelPalette = []string{"#4E79A7", "#F28E2B", "#59A14F", "#E15759", "#76B7B2", "#EDC948",
	"#B07AA1", "#FF9DA7", "#9C755F", "#BAB0AC", "#86BCB6", "#D37295"}

const (
	fmtEuro = `#,##0.00 "€";[Red]-#,##0.00 "€"`
	fmtPct  = "0.0%"
	blue    = "1F3A5F"
)

// ExcelSerial: date and (wall clock) time as an Excel serial number.
func ExcelSerial(t time.Time) float64 {
	u := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
	return u.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24
}

// ------------------------------------------------------------------ styles

type style struct {
	bold, italic, header, border bool
	numFmt                       string
	fill                         string
	color                        string
	size                         float64
}

type writer struct {
	f      *excelize.File
	styles map[style]int
	err    error
	txs    string // name of the Transactions sheet (in the current language)
}

func (w *writer) id(s style) int {
	if id, ok := w.styles[s]; ok {
		return id
	}
	st := &excelize.Style{Font: &excelize.Font{Bold: s.bold, Italic: s.italic, Color: s.color, Size: s.size}}
	if s.header {
		st.Font.Bold, st.Font.Color = true, "FFFFFF"
		st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{blue}}
		st.Alignment = &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true}
	}
	if s.fill != "" {
		st.Fill = excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{s.fill}}
	}
	if s.border {
		st.Border = []excelize.Border{{Type: "bottom", Color: "BFBFBF", Style: 1}}
	}
	if s.numFmt != "" {
		f := s.numFmt
		st.CustomNumFmt = &f
	}
	id, err := w.f.NewStyle(st)
	if err != nil && w.err == nil {
		w.err = err
	}
	w.styles[s] = id
	return id
}

func cell(col, row int) string {
	c, _ := excelize.CoordinatesToCellName(col, row)
	return c
}

func letter(col int) string {
	c, _ := excelize.ColumnNumberToName(col)
	return c
}

func (w *writer) val(sh string, col, row int, v any, s style) {
	c := cell(col, row)
	if err := w.f.SetCellValue(sh, c, v); err != nil && w.err == nil {
		w.err = err
	}
	if s != (style{}) {
		w.f.SetCellStyle(sh, c, c, w.id(s))
	}
}

func (w *writer) formula(sh string, col, row int, formula string, s style) {
	c := cell(col, row)
	if err := w.f.SetCellFormula(sh, c, formula); err != nil && w.err == nil {
		w.err = err
	}
	if s != (style{}) {
		w.f.SetCellStyle(sh, c, c, w.id(s))
	}
}

func (w *writer) style(sh string, col, row int, s style) {
	c := cell(col, row)
	w.f.SetCellStyle(sh, c, c, w.id(s))
}

func (w *writer) header(sh string, row int, values []string, col int) {
	for i, v := range values {
		w.val(sh, col+i, row, v, style{header: true})
	}
}

func (w *writer) width(sh string, col int, l float64) {
	c := letter(col)
	w.f.SetColWidth(sh, c, c, l)
}

// ------------------------------------------------------------------ formulas

// column of the Transactions sheet, for the formulas
func (w *writer) txCol(c string) string { return w.txs + "!$" + c + ":$" + c }

func (w *writer) sumifs(criteria ...string) string {
	return "SUMIFS(" + w.txCol("G") + "," + strings.Join(criteria, ",") + ")"
}

func (w *writer) dateRange(d0, d1Excluded time.Time) string {
	return fmt.Sprintf(`%s,">="&DATE(%d,%d,%d),%s,"<"&DATE(%d,%d,%d)`, w.txCol("B"), d0.Year(), int(d0.Month()), d0.Day(),
		w.txCol("B"), d1Excluded.Year(), int(d1Excluded.Month()), d1Excluded.Day())
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// monthCategories: the configured categories + those found in the data but no longer configured.
func monthCategories(txs []Transaction, categories []Category) []Category {
	out := append([]Category(nil), categories...)
	known := map[string]bool{}
	for _, c := range categories {
		known[c.Name] = true
	}
	for _, m := range txs {
		if !known[m.Category] {
			out = append(out, Category{Name: m.Category, Type: m.Type, Aliases: []string{}})
			known[m.Category] = true
		}
	}
	return out
}

// WriteMonth rewrites the statement of the month (atomically: temporary file + rename).
func WriteMonth(path string, ym YearMonth, transactions []Transaction, categories []Category, now time.Time) error {
	txs := append([]Transaction(nil), transactions...)
	sort.SliceStable(txs, func(i, j int) bool { return txs[i].Date.Before(txs[j].Date) })
	cats := monthCategories(txs, categories)
	var expenses, income []Category
	colors := map[string]string{}
	for i, c := range cats {
		colors[c.Name] = excelPalette[i%len(excelPalette)]
		if c.Type == Expense {
			expenses = append(expenses, c)
		} else if c.Type == Income {
			income = append(income, c)
		}
	}
	weeks := MonthWeeks(ym)

	f := excelize.NewFile()
	defer f.Close()
	w := &writer{f: f, styles: map[style]int{}, txs: i18n.T("sheet.transactions")}
	summary := i18n.T("sheet.summary")
	f.SetSheetName("Sheet1", summary)
	w.summary(summary, ym, txs, expenses, income, colors, weeks, now)
	for _, s := range weeks {
		name := i18n.T("sheet.week", s.N)
		f.NewSheet(name)
		w.week(name, s, txs, expenses)
	}
	f.NewSheet(w.txs)
	w.transactions(txs)
	yes := true
	f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: &yes})
	f.SetActiveSheet(0)
	// the used range must be right: openpyxl in read-only mode (the first version) trusts it
	for _, sh := range f.GetSheetList() {
		rows, _ := f.GetRows(sh, excelize.Options{RawCellValue: true})
		cols := 1
		for _, r := range rows {
			cols = max(cols, len(r))
		}
		f.SetSheetDimension(sh, "A1:"+cell(cols, max(len(rows), 1)))
	}
	if w.err != nil {
		return w.err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := strings.TrimSuffix(path, ".xlsx") + ".tmp.xlsx"
	if err := f.SaveAs(tmp); err != nil {
		return err
	}
	os.Chmod(tmp, 0o600) // personal data: readable only by the user
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return FileLocked{filepath.Base(path)}
	}
	return nil
}

func (w *writer) summary(sh string, ym YearMonth, txs []Transaction, expenses, income []Category, colors map[string]string,
	weeks []Week, now time.Time) {
	w.val(sh, 1, 1, i18n.T("xl.title", MonthLabel(ym)), style{bold: true, size: 16, color: blue})
	w.val(sh, 1, 2, i18n.T("xl.updated", now.Format("02/01/2006 15:04")), style{italic: true, color: "808080"})

	var excluded []Category
	var excludedNames []string
	for _, c := range expenses {
		if c.ExcludeFromChart {
			excluded = append(excluded, c)
			excludedNames = append(excludedNames, c.Name)
		}
	}
	kpi := [][2]string{
		{i18n.T("xl.total_expenses"), w.sumifs(w.txCol("E"), quote(TypeLabel(Expense)))},
		{i18n.T("xl.total_income"), w.sumifs(w.txCol("E"), quote(TypeLabel(Income)))},
		{i18n.T("xl.balance"), "B5-B4"},
	}
	if len(excluded) > 0 {
		var parts []string
		for _, c := range excluded {
			parts = append(parts, w.sumifs(w.txCol("F"), quote(c.Name)))
		}
		kpi = append(kpi, [2]string{i18n.T("xl.excluded", strings.Join(excludedNames, ", ")),
			strings.Join(parts, "+")}, [2]string{i18n.T("xl.in_chart"), "B4-B7"})
	}
	for i, k := range kpi {
		r := 4 + i
		w.val(sh, 1, r, k[0], style{bold: true, border: true})
		w.formula(sh, 2, r, k[1], style{bold: true, border: true, numFmt: fmtEuro})
	}

	// totals per category
	r0 := 10
	w.header(sh, r0, []string{i18n.T("col.5"), i18n.T("col.4"), i18n.T("xl.total"), i18n.T("xl.pct"), i18n.T("xl.chart_col")}, 1)
	r := r0 + 1
	for _, c := range append(append([]Category(nil), expenses...), income...) {
		w.val(sh, 1, r, c.Name, style{})
		w.val(sh, 2, r, TypeLabel(c.Type), style{})
		w.formula(sh, 3, r, w.sumifs(w.txCol("F"), fmt.Sprintf("A%d", r)), style{numFmt: fmtEuro})
		if c.Type == Expense {
			w.formula(sh, 4, r, fmt.Sprintf("IF($B$4=0,0,C%d/$B$4)", r), style{numFmt: fmtPct})
			in := i18n.T("xl.yes")
			if c.ExcludeFromChart {
				in = i18n.T("xl.no")
			}
			w.val(sh, 5, r, in, style{})
		}
		r++
	}
	lastCat := r - 1

	// data and pie chart: only included expenses with an amount > 0
	totals := map[string]float64{}
	for _, m := range txs {
		if m.Type == Expense {
			totals[m.Category] += m.Amount
		}
	}
	var inChart []Category
	for _, c := range expenses {
		if !c.ExcludeFromChart && totals[c.Name] > 0 {
			inChart = append(inChart, c)
		}
	}
	w.header(sh, r0, []string{i18n.T("xl.chart"), i18n.T("xl.total")}, 8)
	for i, c := range inChart {
		rr := r0 + 1 + i
		w.val(sh, 8, rr, c.Name, style{})
		w.formula(sh, 9, rr, w.sumifs(w.txCol("F"), fmt.Sprintf("H%d", rr)), style{numFmt: fmtEuro})
	}
	if len(inChart) > 0 {
		title := i18n.T("xl.chart_title", MonthLabel(ym))
		if len(excluded) > 0 {
			title += i18n.T("xl.chart_excl", strings.Join(excludedNames, ", "))
		}
		var points []excelize.ChartDataPoint
		for i, c := range inChart {
			points = append(points, excelize.ChartDataPoint{Index: i,
				Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{strings.TrimPrefix(colors[c.Name], "#")}}})
		}
		last := r0 + len(inChart)
		err := w.f.AddChart(sh, "K2", &excelize.Chart{
			Type: excelize.Pie,
			Series: []excelize.ChartSeries{{
				Name:       fmt.Sprintf("%s!$I$%d", sh, r0),
				Categories: fmt.Sprintf("%s!$H$%d:$H$%d", sh, r0+1, last),
				Values:     fmt.Sprintf("%s!$I$%d:$I$%d", sh, r0+1, last),
				DataPoint:  points,
			}},
			Title:     excelize.ChartTitle{Paragraph: []excelize.RichTextRun{{Text: title}}},
			PlotArea:  excelize.ChartPlotArea{ShowPercent: true},
			Legend:    excelize.ChartLegend{Position: "right"},
			Dimension: excelize.ChartDimension{Width: 567, Height: 340},
		})
		if err != nil && w.err == nil {
			w.err = err
		}
	} else {
		w.val(sh, 8, r0+1, i18n.T("xl.no_expenses"), style{italic: true, color: "808080"})
	}

	// weeks x categories
	rs := max(lastCat+3, r0+len(inChart)+3, 22)
	w.val(sh, 1, rs-1, i18n.T("xl.per_week"), style{bold: true, size: 12, color: blue})
	head := []string{i18n.T("col.2"), i18n.T("xl.period")}
	for _, c := range expenses {
		head = append(head, c.Name)
	}
	w.header(sh, rs, append(head, i18n.T("xl.tot_expenses"), i18n.T("xl.income"), i18n.T("xl.balance_short")), 1)
	nc := len(expenses)
	euro := style{numFmt: fmtEuro}
	for i, s := range weeks {
		r := rs + 1 + i
		rng := w.dateRange(s.Start, s.End.AddDate(0, 0, 1))
		w.val(sh, 1, r, i18n.T("sheet.week", s.N), style{bold: true})
		w.val(sh, 2, r, s.Start.Format("02/01")+" – "+s.End.Format("02/01"), style{})
		for j, c := range expenses {
			w.formula(sh, 3+j, r, w.sumifs(w.txCol("F"), quote(c.Name), rng), euro)
		}
		ct, cg := 3+nc, 4+nc
		if nc > 0 {
			w.formula(sh, ct, r, fmt.Sprintf("SUM(%s%d:%s%d)", letter(3), r, letter(2+nc), r), euro)
		} else {
			w.formula(sh, ct, r, "0", euro)
		}
		w.formula(sh, cg, r, w.sumifs(w.txCol("E"), quote(TypeLabel(Income)), rng), euro)
		w.formula(sh, cg+1, r, fmt.Sprintf("%s%d-%s%d", letter(cg), r, letter(ct), r), euro)
	}
	rt := rs + 1 + len(weeks)
	for col := 1; col < 6+nc; col++ {
		w.style(sh, col, rt, style{fill: "F2F2F2"})
	}
	w.val(sh, 1, rt, i18n.T("xl.total"), style{bold: true, fill: "F2F2F2"})
	for col := 3; col < 6+nc; col++ {
		L := letter(col)
		w.formula(sh, col, rt, fmt.Sprintf("SUM(%s%d:%s%d)", L, rs+1, L, rt-1),
			style{bold: true, numFmt: fmtEuro, fill: "F2F2F2"})
	}

	w.width(sh, 1, 42)
	w.width(sh, 2, 16)
	for col := 3; col < 6+nc; col++ {
		w.width(sh, col, 14)
	}
	w.width(sh, 8, 18)
	w.f.SetRowHeight(sh, rs, 32)
}

func (w *writer) week(sh string, s Week, txs []Transaction, expenses []Category) {
	w.val(sh, 1, 1, i18n.T("xl.week_title", s.N, WeekdayName(s.Start), s.Start.Format("02/01"),
		WeekdayName(s.End), s.End.Format("02/01/2006")), style{bold: true, size: 14, color: blue})
	nc := len(expenses)
	head := []string{i18n.T("col.3"), i18n.T("col.1")}
	for _, c := range expenses {
		head = append(head, c.Name)
	}
	w.header(sh, 3, append(head, i18n.T("xl.tot_expenses"), i18n.T("xl.income")), 1)
	euro := style{numFmt: fmtEuro}
	n := days(s.Start, s.End) + 1
	for i := 0; i < n; i++ {
		g := s.Start.AddDate(0, 0, i)
		r := 4 + i
		rng := w.dateRange(g, g.AddDate(0, 0, 1))
		w.val(sh, 1, r, WeekdayName(g), style{bold: true})
		w.val(sh, 2, r, ExcelSerial(g), style{numFmt: "dd/mm/yyyy"})
		for j, c := range expenses {
			w.formula(sh, 3+j, r, w.sumifs(w.txCol("F"), quote(c.Name), rng), euro)
		}
		if nc > 0 {
			w.formula(sh, 3+nc, r, fmt.Sprintf("SUM(C%d:%s%d)", r, letter(2+nc), r), euro)
		} else {
			w.formula(sh, 3+nc, r, "0", euro)
		}
		w.formula(sh, 4+nc, r, w.sumifs(w.txCol("E"), quote(TypeLabel(Income)), rng), euro)
	}
	rt := 4 + n
	for col := 1; col < 5+nc; col++ {
		w.style(sh, col, rt, style{fill: "F2F2F2"})
	}
	w.val(sh, 1, rt, i18n.T("xl.total"), style{bold: true, fill: "F2F2F2"})
	for col := 3; col < 5+nc; col++ {
		L := letter(col)
		w.formula(sh, col, rt, fmt.Sprintf("SUM(%s4:%s%d)", L, L, rt-1), style{bold: true, numFmt: fmtEuro, fill: "F2F2F2"})
	}

	// the week's transactions in detail
	rd := rt + 3
	w.val(sh, 1, rd-1, i18n.T("xl.detail"), style{bold: true, size: 12, color: blue})
	w.header(sh, rd, []string{i18n.T("col.3"), i18n.T("col.1"), i18n.T("xl.time"), i18n.T("col.4"), i18n.T("col.5"),
		i18n.T("col.6"), i18n.T("col.7"), i18n.T("col.8")}, 1)
	r := rd + 1
	for _, m := range txs {
		g := Day(m.Date)
		if g.Before(s.Start) || g.After(s.End) {
			continue
		}
		w.val(sh, 1, r, WeekdayName(m.Date), style{})
		w.val(sh, 2, r, ExcelSerial(g), style{numFmt: "dd/mm/yyyy"})
		w.val(sh, 3, r, m.Date.Format("15:04"), style{})
		w.val(sh, 4, r, TypeLabel(m.Type), style{})
		w.val(sh, 5, r, m.Category, style{})
		amt := style{numFmt: fmtEuro}
		if m.Type == Income {
			amt.color = "2E7D32"
		}
		w.val(sh, 6, r, m.Amount, amt)
		w.val(sh, 7, r, m.Note, style{})
		w.val(sh, 8, r, SourceLabel(m.Source), style{})
		r++
	}
	if r == rd+1 {
		w.val(sh, 1, r, i18n.T("xl.no_transactions"), style{italic: true, color: "808080"})
	}

	w.width(sh, 1, 12)
	w.width(sh, 2, 12)
	for col := 3; col < max(5+nc, 9); col++ {
		w.width(sh, col, 14)
	}
	w.width(sh, 7, 24)
	w.f.SetRowHeight(sh, 3, 32)
	w.f.SetPanes(sh, &excelize.Panes{Freeze: true, XSplit: 2, YSplit: 3, TopLeftCell: "C4", ActivePane: "bottomRight"})
}

func (w *writer) transactions(txs []Transaction) {
	sh := w.txs
	for i, h := range TxHeaders() {
		w.val(sh, 1+i, 1, h, style{})
	}
	for i, m := range txs {
		r := i + 2
		w.val(sh, 1, r, i+1, style{})
		w.val(sh, 2, r, ExcelSerial(m.Date), style{numFmt: "dd/mm/yyyy hh:mm"})
		w.val(sh, 3, r, i18n.T("sheet.week", WeekOf(m.Date)), style{})
		w.val(sh, 4, r, WeekdayName(m.Date), style{})
		w.val(sh, 5, r, TypeLabel(m.Type), style{})
		w.val(sh, 6, r, m.Category, style{})
		w.val(sh, 7, r, m.Amount, style{numFmt: fmtEuro})
		w.val(sh, 8, r, m.Note, style{})
		w.val(sh, 9, r, SourceLabel(m.Source), style{})
		w.val(sh, 10, r, m.Ref, style{})
	}
	last := max(len(txs)+1, 2)
	stripes := true
	if err := w.f.AddTable(sh, &excelize.Table{Range: fmt.Sprintf("A1:J%d", last), Name: sh,
		StyleName: "TableStyleMedium2", ShowRowStripes: &stripes}); err != nil && w.err == nil {
		w.err = err
	}
	for i, l := range []float64{6, 17, 10, 11, 10, 18, 12, 34, 12, 20} {
		w.width(sh, i+1, l)
	}
	w.f.SetPanes(sh, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
}
