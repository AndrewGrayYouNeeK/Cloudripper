import { Events } from "@wailsio/runtime";
import { AppService } from "../bindings/github.com/AndrewGrayYouNeeK/Cloudripper/desktop";
import type {
    BillReport,
    ConnectForm,
    ConnectProvider,
    ConnectState,
    LaterItem,
    ProviderStatus,
    Report,
    WatchState,
} from "../bindings/github.com/AndrewGrayYouNeeK/Cloudripper/internal/runtime/models";
import type {
    Answer as HenadAnswer,
    Status as HenadStatus,
} from "../bindings/github.com/AndrewGrayYouNeeK/Cloudripper/internal/henad/models";
import { openHenadWarning } from "./henadModal";
import henadMark from "./assets/henad-mark.jpg";
import { chooseStart, LIVE_KEY, liveSetting } from "./startScreen";

type Screen = "connect" | "demo" | "providers" | "inventory" | "spend" | "recommendations" | "bills" | "watch" | "henad" | "later";

const panel = document.querySelector("#panel") as HTMLElement;
const statusLine = document.querySelector("#status") as HTMLElement;
const themeButton = document.querySelector("#theme") as HTMLButtonElement;
let screen: Screen = "connect";
let busy = false;
let live = false;
let allRegions = false;
let csvPath = "";
let watchMinutes = 15;
let watchPercent = 25;

function setStatus(text: string): void {
    statusLine.textContent = text;
}

function clear(node: HTMLElement): void {
    while (node.firstChild) {
        node.removeChild(node.firstChild);
    }
}

function el<K extends keyof HTMLElementTagNameMap>(tag: K, text?: string, className?: string): HTMLElementTagNameMap[K] {
    const node = document.createElement(tag);
    if (text !== undefined) {
        node.textContent = text;
    }
    if (className) {
        node.className = className;
    }
    return node;
}

function button(label: string, onClick: () => void, primary = false): HTMLButtonElement {
    const node = el("button", label);
    node.type = "button";
    if (primary) {
        node.className = "primary";
    }
    node.addEventListener("click", onClick);
    return node;
}

function list(items: string[] | null | undefined): HTMLElement {
    const ul = el("ul", undefined, "notes");
    for (const item of items ?? []) {
        ul.append(el("li", item));
    }
    return ul;
}

function table(headers: string[], rows: string[][]): HTMLElement {
    const wrap = el("div", undefined, "table-wrap");
    const tableEl = document.createElement("table");
    const thead = document.createElement("thead");
    const headRow = document.createElement("tr");
    for (const header of headers) {
        headRow.append(el("th", header));
    }
    thead.append(headRow);
    const tbody = document.createElement("tbody");
    if (rows.length === 0) {
        const tr = document.createElement("tr");
        const td = el("td", "No rows.");
        td.colSpan = headers.length;
        tr.append(td);
        tbody.append(tr);
    }
    for (const row of rows) {
        const tr = document.createElement("tr");
        for (const cell of row) {
            tr.append(el("td", cell));
        }
        tbody.append(tr);
    }
    tableEl.append(thead, tbody);
    wrap.append(tableEl);
    return wrap;
}

function banner(text: string | undefined): HTMLElement | null {
    if (!text) {
        return null;
    }
    const node = el("p", text, "banner");
    node.setAttribute("role", "note");
    return node;
}

function stats(pairs: Array<[string, string]>): HTMLElement {
    const wrap = el("div", undefined, "stats");
    for (const [label, value] of pairs) {
        const card = el("div", undefined, "stat");
        card.append(el("p", label), el("strong", value));
        wrap.append(card);
    }
    return wrap;
}

function sampleBadge(): HTMLElement {
    const node = el("p", "SAMPLE DATA · fictional, not your cloud accounts", "sample-badge");
    node.setAttribute("role", "note");
    return node;
}

function setLive(next: boolean): void {
    live = next;
    localStorage.setItem(LIVE_KEY, liveSetting(next));
}

function renderReport(report: Report, showRecs: boolean): void {
    clear(panel);
    if (report.fictional) {
        panel.append(sampleBadge());
    }
    panel.append(el("h1", report.title, undefined));
    const note = banner(report.banner);
    if (note) {
        panel.append(note);
    }
    panel.append(stats([
        ["Estimated total", report.estimated_display],
        ["Actual spend", report.actual_display],
        ["Unpriced rows", String(report.unpriced_count)],
    ]));
    if (report.savings_note) {
        panel.append(el("p", report.savings_note, "note"));
    }
    if (report.empty_message) {
        panel.append(el("p", report.empty_message));
    }
    panel.append(el("h2", "Resources"));
    panel.append(table(
        ["Provider", "Type", "ID", "Name", "Region", "Status", "Spec", "USD", "Source"],
        (report.resources ?? []).map((row) => [
            row.provider, row.type, row.id, row.name, row.region, row.status, row.spec ?? "", row.cost_display, row.cost_source ?? "",
        ]),
    ));
    if (showRecs) {
        panel.append(el("h2", "Recommendations"));
        if (report.potential_savings_display) {
            panel.append(el("p", "Heuristic total: " + report.potential_savings_display, "note"));
        }
        panel.append(table(
            ["Action", "Provider", "Type", "ID", "Savings", "Spec", "Reason"],
            (report.recommendations ?? []).map((row) => [
                row.action, row.provider, row.type, row.id, row.savings_display, row.suggested_spec ?? "", row.reason,
            ]),
        ));
    }
    const warnings = report.warnings ?? [];
    const skipped = report.skipped ?? [];
    if (warnings.length > 0) {
        panel.append(el("h2", "Warnings"));
        panel.append(list(warnings));
    }
    if (skipped.length > 0) {
        panel.append(el("h2", "Not configured"));
        panel.append(list(skipped));
    }
}

function renderBills(report: BillReport): void {
    clear(panel);
    if (report.sample || report.fictional) {
        panel.append(sampleBadge());
    }
    panel.append(el("h1", report.title));
    const note = banner(report.banner);
    if (note) {
        panel.append(note);
    }
    panel.append(el("p", report.note, "note"));
    if (report.empty_message) {
        panel.append(el("p", report.empty_message));
    }
    const headers = report.sample
        ? ["Sample", "Provider", "Account", "Amount", "Date", "Configured", "Status", "Source"]
        : ["Provider", "Account", "Amount", "Date", "Configured", "Status", "Source"];
    panel.append(table(headers, (report.findings ?? []).map((row) => {
        const cells = [row.provider, row.account ?? "", row.amount, row.date ?? "", row.configured, row.status, row.source];
        return report.sample ? ["fictional", ...cells] : cells;
    })));
}

function renderProviders(rows: ProviderStatus[]): void {
    clear(panel);
    panel.append(el("h1", "Provider status"));
    panel.append(el("p", "Status uses the same local credential chain and environment variables as the CLI. Secret values are not shown or stored.", "note"));
    const cards = el("div", undefined, "cards");
    for (const row of rows) {
        const card = el("article", undefined, "card");
        card.append(el("h3", row.name));
        const state = el("p", row.status);
        state.className = "status-" + row.status;
        card.append(state);
        if (row.identity) {
            card.append(el("p", row.identity));
        }
        card.append(el("p", row.detail, "note"));
        cards.append(card);
    }
    panel.append(cards);
}

function renderLater(items: LaterItem[]): void {
    clear(panel);
    panel.append(el("h1", "Coming later"));
    panel.append(el("p", "This version is read-only. These commands stay in the CLI and are not wired to any button here.", "note"));
    const cards = el("div", undefined, "cards");
    for (const item of items) {
        const card = el("article", undefined, "card");
        card.append(el("h3", item.name), el("p", item.detail));
        cards.append(card);
    }
    panel.append(cards);
}

function renderWatch(state: WatchState): void {
    clear(panel);
    panel.append(el("h1", "Watch"));
    panel.append(el("p", state.note, "note"));
    const tools = el("div", undefined, "toolbar");
    const minutes = document.createElement("input");
    minutes.type = "number";
    minutes.min = "1";
    minutes.step = "1";
    minutes.value = String(watchMinutes);
    minutes.id = "watch-minutes";
    minutes.addEventListener("change", () => {
        watchMinutes = Number(minutes.value);
    });
    const minutesLabel = el("label", "Interval (minutes)");
    minutesLabel.htmlFor = minutes.id;
    const percent = document.createElement("input");
    percent.type = "number";
    percent.min = "1";
    percent.step = "1";
    percent.value = String(watchPercent);
    percent.id = "watch-percent";
    percent.addEventListener("change", () => {
        watchPercent = Number(percent.value);
    });
    const percentLabel = el("label", "Threshold percent");
    percentLabel.htmlFor = percent.id;
    tools.append(
        minutesLabel, minutes, percentLabel, percent,
        button("Sample once", () => void runWatchOnce(), true),
        button(state.running ? "Running" : "Start", () => void runWatchStart(), !state.running),
        button("Stop", () => void runWatchStop()),
    );
    panel.append(tools);
    panel.append(stats([
        ["Slack", state.slack_configured ? "configured" : "not configured"],
        ["Email", state.email_configured ? "configured" : "not configured"],
        ["OS notifications", state.os_notifications ? "on" : "off"],
        ["Last total", state.last_total || "none yet"],
    ]));
    if (state.last_error) {
        panel.append(el("p", state.last_error));
    }
    panel.append(el("h2", "Alerts"));
    panel.append(table(
        ["When", "Scope", "Message"],
        (state.alerts ?? []).map((alert) => [alert.at, alert.scope, alert.message]),
    ));
    if ((state.log ?? []).length > 0) {
        panel.append(el("h2", "Log"));
        panel.append(list(state.log));
    }
}

let henadAnswer: HenadAnswer | null = null;
let henadQuestion = "";

function renderHenad(status: HenadStatus): void {
    clear(panel);
    const head = el("div", undefined, "henad-head");
    const mark = el("img", undefined, "henad-mark");
    mark.src = henadMark;
    mark.alt = "Henad";
    const titles = el("div");
    titles.append(el("h1", "Henad"), el("p", status.slogan, "note"));
    head.append(mark, titles);
    panel.append(head);

    const switchBox = document.createElement("input");
    switchBox.type = "checkbox";
    switchBox.id = "henad-switch";
    switchBox.setAttribute("role", "switch");
    switchBox.checked = status.enabled;
    switchBox.setAttribute("aria-checked", status.enabled ? "true" : "false");
    const switchLabel = el("label", status.enabled ? "Henad is on" : "Henad is off");
    switchLabel.className = "check henad-switch";
    switchLabel.htmlFor = switchBox.id;
    switchLabel.prepend(switchBox);
    switchBox.addEventListener("change", () => {
        if (switchBox.checked) {
            // Stay off until the warning is confirmed.
            switchBox.checked = false;
            void turnHenadOn(status);
        } else {
            void turnHenadOff();
        }
    });
    panel.append(switchLabel);
    panel.append(el("p", status.message, "note"));

    if (!status.enabled) {
        panel.append(el("h2", "What Henad does"));
        panel.append(list([
            "Explains cost spikes from your Watch samples.",
            "Suggests where to save, using CloudRipper's own recommendations.",
            "Answers questions about your inventory.",
            "Off by default. It runs on the Ollama model on this computer and sends nothing off this machine.",
        ]));
        return;
    }

    const bar = toolbar("henad", true, false);
    bar.append(
        button("Explain cost spikes", () => void askHenad("spikes", "")),
        button("Suggest savings", () => void askHenad("savings", ""), true),
    );
    panel.append(bar);

    const askRow = el("div", undefined, "toolbar");
    const input = document.createElement("input");
    input.type = "text";
    input.id = "henad-question";
    input.className = "henad-question";
    input.placeholder = "Ask about your inventory, e.g. Which resources cost the most?";
    input.value = henadQuestion;
    input.addEventListener("input", () => {
        henadQuestion = input.value;
    });
    input.addEventListener("keydown", (event) => {
        if (event.key === "Enter" && input.value.trim()) {
            void askHenad("ask", input.value);
        }
    });
    const inputLabel = el("label", "Question");
    inputLabel.htmlFor = input.id;
    askRow.append(inputLabel, input, button("Ask Henad", () => {
        if (input.value.trim()) {
            void askHenad("ask", input.value);
        }
    }));
    panel.append(askRow);

    if (henadAnswer) {
        const card = el("article", undefined, "card henad-answer");
        card.append(el("h3", "Henad (offline · " + henadAnswer.model + ")"));
        for (const para of henadAnswer.text.split(/\n{2,}/)) {
            card.append(el("p", para));
        }
        if (!live) {
            card.append(el("p", "Based on the fictional sample. Tick \"Use my cloud accounts\" for your real inventory.", "note"));
        }
        panel.append(card);
    }
}

async function turnHenadOn(status: HenadStatus): Promise<void> {
    const typed = await openHenadWarning({
        title: status.warning_title,
        lines: status.warning ?? [],
        phrase: status.phrase,
        markSrc: henadMark,
    });
    if (typed === null) {
        setStatus("Cancelled. Henad stays off.");
        return;
    }
    try {
        renderHenad(await AppService.HenadEnable(typed, ""));
        setStatus("Henad is on. It uses local Ollama only.");
    } catch (err) {
        renderHenad(await AppService.HenadStatus());
        setStatus(errorText(err));
    }
}

async function turnHenadOff(): Promise<void> {
    try {
        henadAnswer = null;
        renderHenad(await AppService.HenadDisable());
        setStatus("Henad is off.");
    } catch (err) {
        setStatus(errorText(err));
    }
}

async function askHenad(task: "ask" | "savings" | "spikes", question: string): Promise<void> {
    if (busy) {
        return;
    }
    busy = true;
    setStatus("Henad is thinking on this computer…");
    try {
        henadAnswer = await AppService.HenadAsk(task, question, live, allRegions);
        renderHenad(await AppService.HenadStatus());
        setStatus("Answered by local Ollama. Nothing left this machine.");
    } catch (err) {
        setStatus(errorText(err));
    } finally {
        busy = false;
    }
}

// ---- Connect screen ----

let connectState: ConnectState | null = null;
const forms: Record<string, ConnectForm> = {};
const testResults: Record<string, { ok: boolean; text: string }> = {};

function emptyForm(): ConnectForm {
    return {
        aws_profile: "",
        aws_region: "",
        gcp_project: "",
        gcp_billing_table: "",
        azure_subscription_id: "",
        azure_resource_group: "",
        cloudflare_account_id: "",
        cloudflare_api_token: "",
    };
}

function formFor(p: ConnectProvider): ConnectForm {
    if (!forms[p.id]) {
        forms[p.id] = { ...emptyForm(), ...p.saved, cloudflare_api_token: "" };
    }
    return forms[p.id];
}

type FormKey = keyof ConnectForm;

function field(p: ConnectProvider, key: FormKey, label: string, opts: { placeholder?: string; secret?: boolean; list?: string; hint?: string } = {}): HTMLElement {
    const form = formFor(p);
    const wrap = el("div", undefined, "field");
    const input = document.createElement("input");
    input.id = "connect-" + p.id + "-" + key;
    input.type = opts.secret ? "password" : "text";
    input.autocomplete = "off";
    input.spellcheck = false;
    input.value = form[key] ?? "";
    if (opts.placeholder) {
        input.placeholder = opts.placeholder;
    }
    if (opts.list) {
        input.setAttribute("list", opts.list);
    }
    input.addEventListener("input", () => {
        form[key] = input.value;
    });
    const labelEl = el("label", label);
    labelEl.htmlFor = input.id;
    wrap.append(labelEl, input);
    if (opts.hint) {
        wrap.append(el("p", opts.hint, "note"));
    }
    return wrap;
}

function providerHelp(p: ConnectProvider): string {
    switch (p.id) {
    case "aws":
        return "Uses your AWS CLI profiles in ~/.aws (including SSO; run `aws sso login` first for SSO profiles). Leave the profile empty to use the default credential chain.";
    case "gcp":
        return "Uses Google Application Default Credentials. Run `gcloud auth application-default login` once in a terminal. The billing table is optional and is only needed for actual GCP spend.";
    case "azure":
        return "Uses Azure's default credential chain, for example `az login` in a terminal (the Azure CLI must be installed). The resource group is optional.";
    default:
        return "Use a read-only API token, not the Global API Key. See \"Cloudflare token scopes\" in the README. The token is saved in your system keychain and is never shown again.";
    }
}

function providerFields(p: ConnectProvider): HTMLElement[] {
    switch (p.id) {
    case "aws": {
        const profiles = connectState?.aws_profiles ?? [];
        const listId = "aws-profile-list";
        const datalist = document.createElement("datalist");
        datalist.id = listId;
        for (const prof of profiles) {
            const opt = document.createElement("option");
            opt.value = prof.name;
            if (prof.region) {
                opt.label = prof.name + " (" + prof.region + ")";
            }
            datalist.append(opt);
        }
        const found = profiles.length > 0
            ? "Found in ~/.aws: " + profiles.map((x) => x.name).join(", ")
            : "No profiles found in ~/.aws.";
        const profileField = field(p, "aws_profile", "Profile", { placeholder: "default", list: listId, hint: found });
        profileField.append(datalist);
        return [profileField, field(p, "aws_region", "Region", { placeholder: "us-east-1" })];
    }
    case "gcp":
        return [
            field(p, "gcp_project", "Project ID", { placeholder: "my-project-id" }),
            field(p, "gcp_billing_table", "Billing export table (optional)", { placeholder: "project.dataset.table" }),
        ];
    case "azure":
        return [
            field(p, "azure_subscription_id", "Subscription ID", { placeholder: "00000000-0000-0000-0000-000000000000" }),
            field(p, "azure_resource_group", "Resource group (optional)"),
        ];
    default:
        return [
            field(p, "cloudflare_account_id", "Account ID"),
            field(p, "cloudflare_api_token", "API token", {
                secret: true,
                placeholder: p.token_saved ? "Saved in the keychain. Leave empty to keep it." : "Paste a read-only API token",
            }),
        ];
    }
}

function sourceText(p: ConnectProvider): string {
    switch (p.source) {
    case "saved":
        return "saved in CloudRipper";
    case "environment":
        return "from environment variables";
    case "detected":
        return "detected from ~/.aws";
    default:
        return "";
    }
}

function hasSaved(p: ConnectProvider): boolean {
    const s = p.saved;
    return p.token_saved || [s.aws_profile, s.aws_region, s.gcp_project, s.gcp_billing_table, s.azure_subscription_id, s.azure_resource_group, s.cloudflare_account_id]
        .some((v) => (v ?? "").trim() !== "");
}

function renderConnect(): void {
    clear(panel);
    const state = connectState;
    panel.append(el("h1", "Connect your clouds"));
    panel.append(el("p", "CloudRipper only reads. Testing or scanning never changes anything in your accounts.", "note"));
    if (!state) {
        panel.append(el("p", "Connection settings could not be read."));
        return;
    }
    const top = el("div", undefined, "toolbar");
    if (state.any_connected) {
        top.append(button("Open live inventory", () => {
            setLive(true);
            void showScreen("inventory");
        }, true));
    } else {
        panel.append(el("p", "Nothing is connected yet. Connect at least one cloud below to see your real inventory and spend.", "banner"));
    }
    top.append(button("View the sample (fictional data)", () => void showScreen("demo"), !state.any_connected));
    panel.append(top);

    for (const issue of state.issues ?? []) {
        panel.append(el("p", issue, "note"));
    }

    const cards = el("div", undefined, "connect-cards");
    for (const p of state.providers ?? []) {
        const card = el("article", undefined, "card connect-card");
        card.append(el("h2", p.name));
        const status = el("p", p.connected ? "Connected · " + sourceText(p) : "Not connected", p.connected ? "status-found" : "status-missing");
        card.append(status);
        if (p.summary) {
            card.append(el("p", p.summary));
        }
        if ((p.env_overrides ?? []).length > 0) {
            card.append(el("p", "Set in the environment, and used instead of saved values: " + (p.env_overrides ?? []).join(", "), "note"));
        }
        card.append(el("p", providerHelp(p), "note"));
        const fields = el("div", undefined, "fields");
        fields.append(...providerFields(p));
        card.append(fields);
        const actions = el("div", undefined, "toolbar");
        actions.append(
            button("Test connection", () => void testProvider(p.id)),
            button("Save", () => void saveProvider(p.id), true),
        );
        if (hasSaved(p)) {
            actions.append(button("Remove", () => void removeProvider(p.id)));
        }
        card.append(actions);
        const result = testResults[p.id];
        const out = el("p", result?.text ?? "", result ? (result.ok ? "status-found" : "status-error") : "note");
        out.setAttribute("role", "status");
        out.setAttribute("aria-live", "polite");
        card.append(out);
        cards.append(card);
    }
    panel.append(cards);
    panel.append(el("p", "Settings are saved in " + state.settings_path + " and the Cloudflare API token in your system keychain, never in that file. The CLI reads the same settings. Environment variables, when set, take priority.", "note"));
}

async function testProvider(id: string): Promise<void> {
    if (busy) {
        return;
    }
    busy = true;
    testResults[id] = { ok: true, text: "Testing (read-only)…" };
    renderConnect();
    setStatus("Testing the connection. Nothing is changed.");
    try {
        const res = await AppService.ConnectTest(id, forms[id] ?? emptyForm());
        testResults[id] = { ok: res.ok, text: res.message };
        setStatus(res.ok ? "Test passed." : "Test failed.");
    } catch (err) {
        testResults[id] = { ok: false, text: errorText(err) };
        setStatus("Test failed.");
    } finally {
        busy = false;
        renderConnect();
    }
}

async function saveProvider(id: string): Promise<void> {
    if (busy) {
        return;
    }
    busy = true;
    const wasConnected = connectState?.any_connected ?? false;
    try {
        connectState = await AppService.ConnectSave(id, forms[id] ?? emptyForm());
        delete forms[id];
        testResults[id] = { ok: true, text: "Saved." };
        if (!wasConnected && connectState.any_connected) {
            setLive(true);
        }
        setStatus("Saved.");
    } catch (err) {
        testResults[id] = { ok: false, text: errorText(err) };
        setStatus("Not saved.");
    } finally {
        busy = false;
        renderConnect();
    }
}

async function removeProvider(id: string): Promise<void> {
    if (busy) {
        return;
    }
    busy = true;
    try {
        connectState = await AppService.ConnectRemove(id);
        delete forms[id];
        testResults[id] = { ok: true, text: "Removed saved settings." };
        setStatus("Removed.");
    } catch (err) {
        testResults[id] = { ok: false, text: errorText(err) };
        setStatus("Not removed.");
    } finally {
        busy = false;
        renderConnect();
    }
}

function toolbar(exportScreen: string, includeLive: boolean, includeExport = true): HTMLElement {
    const bar = el("div", undefined, "toolbar");
    if (includeLive) {
        const liveBox = document.createElement("input");
        liveBox.type = "checkbox";
        liveBox.checked = live;
        liveBox.id = "live-toggle";
        liveBox.addEventListener("change", () => {
            setLive(liveBox.checked);
            void showScreen(screen);
        });
        const liveLabel = el("label", "Use my cloud accounts");
        liveLabel.className = "check";
        liveLabel.htmlFor = liveBox.id;
        liveLabel.prepend(liveBox);
        const regionBox = document.createElement("input");
        regionBox.type = "checkbox";
        regionBox.checked = allRegions;
        regionBox.id = "regions-toggle";
        regionBox.disabled = !live;
        regionBox.addEventListener("change", () => {
            allRegions = regionBox.checked;
            void showScreen(screen);
        });
        const regionLabel = el("label", "All enabled AWS regions");
        regionLabel.className = "check";
        regionLabel.htmlFor = regionBox.id;
        regionLabel.prepend(regionBox);
        bar.append(liveLabel, regionLabel);
    }
    if (includeExport) {
        for (const format of ["html", "csv", "json"] as const) {
            bar.append(button("Export " + format.toUpperCase(), () => void exportView(exportScreen, format)));
        }
    }
    return bar;
}

async function showScreen(next: Screen): Promise<void> {
    screen = next;
    for (const node of document.querySelectorAll<HTMLButtonElement>("[data-screen]")) {
        if (node.dataset.screen === next) {
            node.setAttribute("aria-current", "page");
        } else {
            node.removeAttribute("aria-current");
        }
    }
    setStatus("Loading…");
    busy = true;
    try {
        if (next === "connect") {
            connectState = await AppService.ConnectState();
            renderConnect();
            setStatus(connectState.any_connected ? "Connected clouds are read-only. Nothing is changed." : "Connect a cloud account, or view the fictional sample.");
            return;
        }
        if (next === "demo") {
            const report = await AppService.Demo();
            renderReport(report, true);
            panel.prepend(toolbar("demo", false));
            setStatus("Fictional sample. No credentials and no network.");
            return;
        }
        if (next === "providers") {
            const rows = await AppService.Providers();
            renderProviders(rows ?? []);
            setStatus("Credential check finished.");
            return;
        }
        if (next === "inventory" || next === "spend" || next === "recommendations") {
            const report = next === "inventory"
                ? await AppService.Inventory(live, allRegions)
                : next === "spend"
                    ? await AppService.Spend(live, allRegions)
                    : await AppService.Recommendations(live, allRegions);
            renderReport(report, next === "recommendations");
            panel.prepend(toolbar(next, true));
            setStatus(live ? "Live read-only scan." : "Showing the fictional sample.");
            return;
        }
        if (next === "bills") {
            const report = await AppService.Bills(!live, live ? csvPath : "");
            renderBills(report);
            const bar = toolbar("bills", true);
            bar.append(button("Choose CSV", () => void chooseCSV()));
            panel.prepend(bar);
            setStatus(live ? (csvPath ? "Using the selected CSV." : "Using configured mail, if any.") : "Embedded fictional card export.");
            return;
        }
        if (next === "henad") {
            renderHenad(await AppService.HenadStatus());
            setStatus("Henad runs on local Ollama only. Nothing leaves this machine.");
            return;
        }
        if (next === "watch") {
            renderWatch(await AppService.WatchState());
            setStatus("Watch does not change cloud resources.");
            return;
        }
        const later = await AppService.ComingLater();
        renderLater(later ?? []);
        setStatus("");
    } catch (err) {
        clear(panel);
        panel.append(el("h1", "Something went wrong"), el("p", errorText(err)));
        if (live && next !== "connect") {
            const bar = el("div", undefined, "toolbar");
            bar.append(
                button("Check my connections", () => void showScreen("connect"), true),
                button("Show the fictional sample instead", () => {
                    setLive(false);
                    void showScreen(next);
                }),
            );
            panel.append(bar);
        }
        setStatus("The last action failed.");
    } finally {
        busy = false;
    }
}

async function exportView(exportScreen: string, format: "html" | "csv" | "json"): Promise<void> {
    if (busy) {
        return;
    }
    setStatus("Choose where to save the file…");
    try {
        const path = await AppService.Export(exportScreen, format, live && exportScreen !== "demo", allRegions, csvPath);
        setStatus(path ? "Saved " + path : "Export cancelled.");
    } catch (err) {
        setStatus(errorText(err));
    }
}

async function chooseCSV(): Promise<void> {
    try {
        const path = await AppService.ChooseCSV();
        if (!path) {
            setStatus("CSV selection cancelled.");
            return;
        }
        csvPath = path;
        setLive(true);
        await showScreen("bills");
    } catch (err) {
        setStatus(errorText(err));
    }
}

async function runWatchOnce(): Promise<void> {
    setStatus("Taking one sample…");
    try {
        renderWatch(await AppService.WatchOnce(watchMinutes, watchPercent));
        setStatus("Sample finished.");
    } catch (err) {
        setStatus(errorText(err));
    }
}

async function runWatchStart(): Promise<void> {
    setStatus("Watch started.");
    try {
        renderWatch(await AppService.WatchStart(watchMinutes, watchPercent));
    } catch (err) {
        setStatus(errorText(err));
    }
}

async function runWatchStop(): Promise<void> {
    renderWatch(await AppService.WatchStop());
    setStatus("Watch stopped.");
}

function errorText(err: unknown): string {
    if (err instanceof Error) {
        return err.message;
    }
    return String(err);
}

function applyTheme(theme: string): void {
    if (theme === "light" || theme === "dark") {
        document.documentElement.dataset.theme = theme;
    } else {
        delete document.documentElement.dataset.theme;
    }
    const dark = theme === "dark" || (theme !== "light" && window.matchMedia("(prefers-color-scheme: dark)").matches);
    themeButton.setAttribute("aria-pressed", dark ? "true" : "false");
    themeButton.textContent = dark ? "Dark theme" : "Light theme";
}

themeButton.addEventListener("click", () => {
    const current = document.documentElement.dataset.theme
        ?? (window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
    const next = current === "dark" ? "light" : "dark";
    localStorage.setItem("cloudripper-theme", next);
    applyTheme(next);
});

const screenOrder: Screen[] = ["connect", "inventory", "spend", "recommendations", "bills", "watch", "henad", "providers", "demo", "later"];

for (const node of document.querySelectorAll<HTMLButtonElement>("[data-screen]")) {
    node.addEventListener("click", () => {
        const next = node.dataset.screen as Screen;
        void showScreen(next);
    });
}

document.addEventListener("keydown", (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey) {
        return;
    }
    if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) {
        return;
    }
    const index = event.key === "0" ? 9 : Number(event.key) - 1;
    if (index >= 0 && index < screenOrder.length) {
        event.preventDefault();
        void showScreen(screenOrder[index]);
    }
});

Events.On("watch:update", (event) => {
    if (screen !== "watch") {
        return;
    }
    const data = event.data as WatchState;
    renderWatch(data);
});

async function boot(): Promise<void> {
    try {
        connectState = await AppService.ConnectState();
    } catch (err) {
        connectState = null;
        setStatus(errorText(err));
    }
    const start = chooseStart(connectState?.any_connected ?? false, localStorage.getItem(LIVE_KEY));
    live = start.live;
    await showScreen(start.screen);
}

applyTheme(localStorage.getItem("cloudripper-theme") ?? "system");
void boot();
