export namespace app {
	
	export class AutomationsResult {
	    when: string;
	    sent: string[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new AutomationsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.when = source["when"];
	        this.sent = source["sent"];
	        this.error = source["error"];
	    }
	}
	export class BankJSON {
	    ref: string;
	    date: string;
	    amount: number;
	    description: string;
	    category: string;
	
	    static createFrom(source: any = {}) {
	        return new BankJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.date = source["date"];
	        this.amount = source["amount"];
	        this.description = source["description"];
	        this.category = source["category"];
	    }
	}
	export class MatchJSON {
	    bank: BankJSON;
	    recorded: core.TransactionJSON;
	
	    static createFrom(source: any = {}) {
	        return new MatchJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bank = this.convertValues(source["bank"], BankJSON);
	        this.recorded = this.convertValues(source["recorded"], core.TransactionJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BankComparisonJSON {
	    start: string;
	    end: string;
	    skipped: number;
	    tolerance: number;
	    matched: MatchJSON[];
	    only_bank: BankJSON[];
	    only_recorded: core.TransactionJSON[];
	    ignored: BankJSON[];
	
	    static createFrom(source: any = {}) {
	        return new BankComparisonJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.skipped = source["skipped"];
	        this.tolerance = source["tolerance"];
	        this.matched = this.convertValues(source["matched"], MatchJSON);
	        this.only_bank = this.convertValues(source["only_bank"], BankJSON);
	        this.only_recorded = this.convertValues(source["only_recorded"], core.TransactionJSON);
	        this.ignored = this.convertValues(source["ignored"], BankJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BankFile {
	    name: string;
	    header: string[];
	    preview: string[][];
	    rows: number;
	    mapping: core.MappingJSON;
	
	    static createFrom(source: any = {}) {
	        return new BankFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.header = source["header"];
	        this.preview = source["preview"];
	        this.rows = source["rows"];
	        this.mapping = this.convertValues(source["mapping"], core.MappingJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class BudgetAverages {
	    averages: Record<string, number>;
	    months: number;
	
	    static createFrom(source: any = {}) {
	        return new BudgetAverages(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.averages = source["averages"];
	        this.months = source["months"];
	    }
	}
	export class ExportChoiceJSON {
	    action: string;
	    ref: string;

	    static createFrom(source: any = {}) {
	        return new ExportChoiceJSON(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.ref = source["ref"];
	    }
	}
	export class ExportResultJSON {
	    months: string[];
	    added: number;
	    marked: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportResultJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.months = source["months"];
	        this.added = source["added"];
	        this.marked = source["marked"];
	        this.warning = source["warning"];
	    }
	}
	export class FromBank {
	    ref: string;
	    category: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new FromBank(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.category = source["category"];
	        this.note = source["note"];
	    }
	}
	export class Info {
	    data_dir: string;
	    statements_dir: string;
	    first_run: boolean;
	    version: string;
	    language: string;
	    reports: boolean;
	    safety: string;
	    beta_updates: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data_dir = source["data_dir"];
	        this.statements_dir = source["statements_dir"];
	        this.first_run = source["first_run"];
	        this.version = source["version"];
	        this.language = source["language"];
	        this.reports = source["reports"];
	        this.safety = source["safety"];
	        this.beta_updates = source["beta_updates"];
	    }
	}
	export class SettingsIn {
	    initial_balance: number;
	    initial_balance_date: string;
	    output_dir: string;
	    mark_exported: boolean;
	    log_in_chat: boolean;
	    chat_commands: boolean;
	    monthly_report: boolean;
	    review_reminder_days: number;
	    pay_day: number;
	    salary_category: string;
	    savings_goal: number;
	    extraordinary_threshold: number;
	
	    static createFrom(source: any = {}) {
	        return new SettingsIn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initial_balance = source["initial_balance"];
	        this.initial_balance_date = source["initial_balance_date"];
	        this.output_dir = source["output_dir"];
	        this.mark_exported = source["mark_exported"];
	        this.log_in_chat = source["log_in_chat"];
	        this.chat_commands = source["chat_commands"];
	        this.monthly_report = source["monthly_report"];
	        this.review_reminder_days = source["review_reminder_days"];
	        this.pay_day = source["pay_day"];
	        this.salary_category = source["salary_category"];
	        this.savings_goal = source["savings_goal"];
	        this.extraordinary_threshold = source["extraordinary_threshold"];
	    }
	}
	export class InitialSetup {
	    settings: SettingsIn;
	    categories: core.CategoryJSON[];
	    fixed_costs: core.FixedCostJSON[];
	    budget: core.BudgetJSON;
	
	    static createFrom(source: any = {}) {
	        return new InitialSetup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.settings = this.convertValues(source["settings"], SettingsIn);
	        this.categories = this.convertValues(source["categories"], core.CategoryJSON);
	        this.fixed_costs = this.convertValues(source["fixed_costs"], core.FixedCostJSON);
	        this.budget = this.convertValues(source["budget"], core.BudgetJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class MessageJSON {
	    id: number;
	    date: string;
	    text: string;
	    written_category: string;
	    amount: number;
	    note: string;
	    category: string;
	    error: string;
	    suggestion: string;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new MessageJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.date = source["date"];
	        this.text = source["text"];
	        this.written_category = source["written_category"];
	        this.amount = source["amount"];
	        this.note = source["note"];
	        this.category = source["category"];
	        this.error = source["error"];
	        this.suggestion = source["suggestion"];
	        this.warning = source["warning"];
	    }
	}
	export class PreviewJSON {
	    from_start: boolean;
	    valid: MessageJSON[];
	    to_map: MessageJSON[];
	    invalid: MessageJSON[];
	    already_present: number;
	    linked_refs: string[];
	    fixed_costs: core.TransactionJSON[];
	    anomalies: number;
	
	    static createFrom(source: any = {}) {
	        return new PreviewJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from_start = source["from_start"];
	        this.valid = this.convertValues(source["valid"], MessageJSON);
	        this.to_map = this.convertValues(source["to_map"], MessageJSON);
	        this.invalid = this.convertValues(source["invalid"], MessageJSON);
	        this.already_present = source["already_present"];
	        this.linked_refs = source["linked_refs"];
	        this.fixed_costs = this.convertValues(source["fixed_costs"], core.TransactionJSON);
	        this.anomalies = source["anomalies"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ReportIn {
	    description: string;
	    technical: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReportIn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.description = source["description"];
	        this.technical = source["technical"];
	    }
	}
	
	export class IPhoneProfile {
	    code: string;
	    warnings: string[];

	    static createFrom(source: any = {}) {
	        return new IPhoneProfile(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.warnings = source["warnings"];
	    }
	}

	export class Shortcut {
	    configured: boolean;
	    bot: string;
	    sent: boolean;
	    stale: boolean;
	    outdated: boolean;
	    legacy: boolean;
	    guide: string;
	    download: string;

	    static createFrom(source: any = {}) {
	        return new Shortcut(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	        this.bot = source["bot"];
	        this.sent = source["sent"];
	        this.stale = source["stale"];
	        this.outdated = source["outdated"];
	        this.legacy = source["legacy"];
	        this.guide = source["guide"];
	        this.download = source["download"];
	    }
	}
	export class TransactionIn {
	    date: string;
	    category: string;
	    amount: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new TransactionIn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.category = source["category"];
	        this.amount = source["amount"];
	        this.note = source["note"];
	    }
	}
	export class UpdateInfo {
	    current: string;
	    latest: string;
	    available: boolean;
	    notes: string;
	    page: string;
	    supported: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.available = source["available"];
	        this.notes = source["notes"];
	        this.page = source["page"];
	        this.supported = source["supported"];
	    }
	}

}

export namespace chat {
	
	export class Chat {
	    id: number;
	    name: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new Chat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	    }
	}
	export class Status {
	    configured: boolean;
	    connected: boolean;
	    user: string;
	    chat: string;
	    chat_type?: string;
	    error: string;
	    has_chat: boolean;
	    channel_pending: boolean;

	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configured = source["configured"];
	        this.connected = source["connected"];
	        this.user = source["user"];
	        this.chat = source["chat"];
	        this.chat_type = source["chat_type"];
	        this.error = source["error"];
	        this.has_chat = source["has_chat"];
	        this.channel_pending = source["channel_pending"];
	    }
	}

}

export namespace core {

	export class AccountValue {
	    id: string;
	    name: string;
	    kind: string;
	    amount: number;

	    static createFrom(source: any = {}) {
	        return new AccountValue(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.amount = source["amount"];
	    }
	}
	export class OrderedMap {
	    Keys: string[];
	    Values: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new OrderedMap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Keys = source["Keys"];
	        this.Values = source["Values"];
	    }
	}
	export class BudgetJSON {
	    total: number;
	    categories: OrderedMap;
	    carry_over: boolean;
	    alert_threshold: number;
	
	    static createFrom(source: any = {}) {
	        return new BudgetJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.categories = this.convertValues(source["categories"], OrderedMap);
	        this.carry_over = source["carry_over"];
	        this.alert_threshold = source["alert_threshold"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BudgetLineJSON {
	    name: string;
	    base: number;
	    carry_in: number;
	    spent: number;
	    budget: number;
	    remaining: number;
	    ratio: number;
	    over: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BudgetLineJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.base = source["base"];
	        this.carry_in = source["carry_in"];
	        this.spent = source["spent"];
	        this.budget = source["budget"];
	        this.remaining = source["remaining"];
	        this.ratio = source["ratio"];
	        this.over = source["over"];
	    }
	}
	export class CategoryJSON {
	    name: string;
	    type: string;
	    aliases: string[];
	    exclude_from_chart: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CategoryJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.aliases = source["aliases"];
	        this.exclude_from_chart = source["exclude_from_chart"];
	    }
	}
	export class CheckpointJSON {
	    date: string;
	    actual_balance: number;
	    estimated_balance: number;
	    adjustment: number;
	    adjustment_ref: string;
	    expenses: number;
	    income: number;
	    n_transactions: number;
	    note: string;
	    created_at: string;
	    id: string;
	    validated_balance: number;
	    drift?: number;
	
	    static createFrom(source: any = {}) {
	        return new CheckpointJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.actual_balance = source["actual_balance"];
	        this.estimated_balance = source["estimated_balance"];
	        this.adjustment = source["adjustment"];
	        this.adjustment_ref = source["adjustment_ref"];
	        this.expenses = source["expenses"];
	        this.income = source["income"];
	        this.n_transactions = source["n_transactions"];
	        this.note = source["note"];
	        this.created_at = source["created_at"];
	        this.id = source["id"];
	        this.validated_balance = source["validated_balance"];
	        this.drift = source["drift"];
	    }
	}
	export class Comparison {
	    expenses: number;
	    income: number;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new Comparison(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.expenses = source["expenses"];
	        this.income = source["income"];
	        this.label = source["label"];
	    }
	}
	export class ReviewData {
	    start: string;
	    checkpoints: CheckpointJSON[];
	    pending: TransactionJSON[];
	
	    static createFrom(source: any = {}) {
	        return new ReviewData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.checkpoints = this.convertValues(source["checkpoints"], CheckpointJSON);
	        this.pending = this.convertValues(source["pending"], TransactionJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ForecastData {
	    today: string;
	    ready: boolean;
	    start: string;
	    end: string;
	    updated_to: string;
	    pay_day: number;
	    pay_day_auto: boolean;
	    balance_today: number;
	    balance_before_salary?: number;
	    savings_goal: number;
	    target: number;
	    fixed_net: number;
	    available: number;
	    per_day: number;
	    per_day_limit: number;
	    variable_expenses: number;
	    total_expenses: number;
	    income: number;
	    daily_average: number;
	    period_days: number;
	    days_left: number;
	    days_with_data: number;
	    days_behind: number;
	    days_to_project: number;
	    expected_balance: number;
	    expected_savings?: number;
	    margin: number;
	    red_day?: string;
	    outcome: string;
	    few_data: boolean;
	    outcome_text: string;
	    upcoming_fixed: TransactionJSON[];
	    extraordinary: TransactionJSON[];
	    series: any[][];
	    projection: any[][];
	
	    static createFrom(source: any = {}) {
	        return new ForecastData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.today = source["today"];
	        this.ready = source["ready"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.updated_to = source["updated_to"];
	        this.pay_day = source["pay_day"];
	        this.pay_day_auto = source["pay_day_auto"];
	        this.balance_today = source["balance_today"];
	        this.balance_before_salary = source["balance_before_salary"];
	        this.savings_goal = source["savings_goal"];
	        this.target = source["target"];
	        this.fixed_net = source["fixed_net"];
	        this.available = source["available"];
	        this.per_day = source["per_day"];
	        this.per_day_limit = source["per_day_limit"];
	        this.variable_expenses = source["variable_expenses"];
	        this.total_expenses = source["total_expenses"];
	        this.income = source["income"];
	        this.daily_average = source["daily_average"];
	        this.period_days = source["period_days"];
	        this.days_left = source["days_left"];
	        this.days_with_data = source["days_with_data"];
	        this.days_behind = source["days_behind"];
	        this.days_to_project = source["days_to_project"];
	        this.expected_balance = source["expected_balance"];
	        this.expected_savings = source["expected_savings"];
	        this.margin = source["margin"];
	        this.red_day = source["red_day"];
	        this.outcome = source["outcome"];
	        this.few_data = source["few_data"];
	        this.outcome_text = source["outcome_text"];
	        this.upcoming_fixed = this.convertValues(source["upcoming_fixed"], TransactionJSON);
	        this.extraordinary = this.convertValues(source["extraordinary"], TransactionJSON);
	        this.series = source["series"];
	        this.projection = source["projection"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TransactionJSON {
	    ref: string;
	    date: string;
	    type: string;
	    category: string;
	    amount: number;
	    note: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new TransactionJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.date = source["date"];
	        this.type = source["type"];
	        this.category = source["category"];
	        this.amount = source["amount"];
	        this.note = source["note"];
	        this.source = source["source"];
	    }
	}
	export class MonthData {
	    year: number;
	    month: number;
	    name: string;
	    expenses: number;
	    income: number;
	    comparison?: Comparison;
	    budget: BudgetLineJSON[];
	    transactions: TransactionJSON[];
	
	    static createFrom(source: any = {}) {
	        return new MonthData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.month = source["month"];
	        this.name = source["name"];
	        this.expenses = source["expenses"];
	        this.income = source["income"];
	        this.comparison = this.convertValues(source["comparison"], Comparison);
	        this.budget = this.convertValues(source["budget"], BudgetLineJSON);
	        this.transactions = this.convertValues(source["transactions"], TransactionJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FixedCostJSON {
	    description: string;
	    category: string;
	    amount: number;
	    day: number;
	    from: string;
	    to: string;
	    active: boolean;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new FixedCostJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.description = source["description"];
	        this.category = source["category"];
	        this.amount = source["amount"];
	        this.day = source["day"];
	        this.from = source["from"];
	        this.to = source["to"];
	        this.active = source["active"];
	        this.id = source["id"];
	    }
	}
	export class Data {
	    today: string;
	    estimated_balance_today: number;
	    settings: Record<string, any>;
	    categories: CategoryJSON[];
	    fixed_costs: FixedCostJSON[];
	    budget: BudgetJSON;
	    months: Record<string, MonthData>;
	    forecast: ForecastData;
	    review: ReviewData;
	
	    static createFrom(source: any = {}) {
	        return new Data(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.today = source["today"];
	        this.estimated_balance_today = source["estimated_balance_today"];
	        this.settings = source["settings"];
	        this.categories = this.convertValues(source["categories"], CategoryJSON);
	        this.fixed_costs = this.convertValues(source["fixed_costs"], FixedCostJSON);
	        this.budget = this.convertValues(source["budget"], BudgetJSON);
	        this.months = this.convertValues(source["months"], MonthData, true);
	        this.forecast = this.convertValues(source["forecast"], ForecastData);
	        this.review = this.convertValues(source["review"], ReviewData);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class MappingJSON {
	    date?: number;
	    amount?: number;
	    credits?: number;
	    debits?: number;
	    description: number[];
	
	    static createFrom(source: any = {}) {
	        return new MappingJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.amount = source["amount"];
	        this.credits = source["credits"];
	        this.debits = source["debits"];
	        this.description = source["description"];
	    }
	}
	
	
	

}

