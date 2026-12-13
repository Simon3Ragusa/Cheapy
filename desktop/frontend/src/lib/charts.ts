// Common style of the ECharts charts (axes, tooltip, pie).
import type { EChartsOption } from 'echarts'
import { format } from 'echarts/core'
import type { Theme } from './theme'
import { euro, euro0, percent } from './format'
import { t } from './i18n.svelte'

export function baseTooltip(th: Theme) {
  return {
    backgroundColor: th.surface, borderColor: th.line, padding: [8, 12] as [number, number],
    textStyle: { color: th.fg, fontSize: 12, fontFamily: 'Inter Variable' },
    extraCssText: 'box-shadow:0 6px 24px rgba(0,0,0,.12);border-radius:10px;',
  }
}

export const row = (col: string, name: string, v: string) =>
  `<div style="display:flex;gap:16px;align-items:center;justify-content:space-between;min-width:170px">` +
  `<span><span style="display:inline-block;width:8px;height:8px;border-radius:2px;background:${col};margin-right:6px"></span>${format.encodeHTML(name)}</span>` +
  `<span style="font-variant-numeric:tabular-nums">${format.encodeHTML(v)}</span></div>`

export function categoryAxis(th: Theme, data: string[], extra: Record<string, unknown> = {}) {
  return {
    type: 'category' as const, data,
    axisLine: { lineStyle: { color: th.lineStrong } }, axisTick: { show: false },
    axisLabel: { color: th.muted, fontSize: 11, margin: 10, ...extra },
  }
}

export function euroAxis(th: Theme, extra: Record<string, unknown> = {}) {
  return {
    type: 'value' as const, splitNumber: 4,
    splitLine: { lineStyle: { color: th.line } },
    axisLabel: { color: th.muted, fontSize: 11, formatter: (v: number) => euro0(v) },
    ...extra,
  }
}

/** Ring pie: one slice per item; the selected one stays full, the others fade. */
export function pieOptions(th: Theme, items: { name: string; v: number; color: string }[],
  selected: string | null = null): EChartsOption {
  const tot = items.reduce((s, x) => s + x.v, 0)
  return {
    animationDuration: 450,
    tooltip: {
      trigger: 'item', ...baseTooltip(th),
      formatter: (p: any) => row(p.color, p.name, `${euro(p.value)} · ${percent(p.value / tot)}`),
    },
    series: [{
      type: 'pie', radius: ['58%', '88%'], center: ['50%', '50%'], avoidLabelOverlap: true,
      itemStyle: { borderColor: th.surface, borderWidth: 2, borderRadius: 4 },
      label: {
        show: true, position: 'center', formatter: () => `{a|${euro0(tot)}}\n{b|${t('chart.in_total')}}`,
        rich: { a: { fontSize: 20, fontWeight: 600, color: th.fg, fontFamily: 'Inter Variable' },
          b: { fontSize: 11, color: th.muted, padding: [4, 0, 0, 0] } },
      },
      emphasis: { scale: true, scaleSize: 4, label: { show: true } },
      labelLine: { show: false },
      data: items.map((x) => ({
        name: x.name, value: +x.v.toFixed(2),
        itemStyle: { color: x.color, opacity: selected && selected !== x.name ? 0.25 : 1 },
      })),
    }],
  }
}
