import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const html = readFileSync(new URL("../public/index.html", import.meta.url), "utf8");
const demoOutput = readFileSync(new URL("./demo-output.txt", import.meta.url), "utf8").replace(/\n$/, "");
// The captured `cloudripper demo` transcript says the figures are not real savings.
// That substring is banned only in marketing copy, where it would overclaim.
const marketing = html.replace(/<span data-demo-transcript>[\s\S]*?<\/span>/g, "");
const count = (haystack, needle) => haystack.split(needle).length - 1;
const section = (id) => {
  const start = html.indexOf('<section id="' + id + '"');
  assert.ok(start >= 0, "missing section " + id);
  return html.slice(start, html.indexOf("</section>", start));
};

test("landing copy matches the CLI", () => {
  for (const needle of [
    "AWS, GCP, Azure and Cloudflare",
    "Runs on your machine",
    "Your cloud data is never sent to us",
    "Billing Read",
    "unpriced",
    "scheduled scans",
    "multi-account",
    "team invites",
    "--apply",
    "CHAOS_ENDPOINT",
  ]) {
    assert.ok(html.includes(needle), "missing " + needle);
  }
  for (const banned of [
    "not estimates",
    "no data leaving your machine",
    "we'll email you once",
    "No spam, one email",
    "Real savings",
  ]) {
    assert.equal(marketing.toLowerCase().includes(banned.toLowerCase()), false, "still says " + banned);
  }
});

test("copy says each repeated fact once", () => {
  assert.equal(count(html, "still wins if both are set"), 1);
  assert.equal(count(html, "no mailer"), 0);
  assert.equal(count(html, "does not send you a message"), 0);
  assert.equal(count(html, "when stdin is not a terminal"), 1);
  assert.equal(count(html, "<code>CHAOS_ENDPOINT</code>"), 1);
  assert.equal(count(html, "--allow-prod"), 1);
  const mainCopy = html.slice(html.indexOf("<main"), html.indexOf("</main>"));
  assert.equal(count(mainCopy, "Your cloud data is never sent to us"), 2);
});

test("chaos tests are a secondary bonus section, not the headline", () => {
  const h1 = html.match(/<h1>([\s\S]*?)<\/h1>/)[1];
  assert.equal(/chaos/i.test(h1), false);
  const head = html.slice(0, html.indexOf("<style>"));
  assert.equal(/chaos/i.test(head), false, "chaos should not be in the title or social tags");
  assert.equal(html.includes("Safe chaos tests"), false);
  assert.ok(html.includes('<section id="bonus">'));
  assert.ok(html.includes("<h2>Bonus tools</h2>"));
  assert.ok(html.indexOf('id="bonus"') > html.indexOf('id="how"'));
  assert.ok(html.indexOf('id="bonus"') > html.indexOf('id="pricing"'));
  const features = section("features");
  assert.equal(/chaos/i.test(features), false, "chaos is not a main feature card");
  assert.ok(section("bonus").includes("resilience question"));
});

test("desktop app copy matches v0.3.2 (Connect screen, live Inventory, keychain, read-only)", () => {
  assert.equal(html.includes("opens on the embedded fictional sample"), false);
  assert.ok(html.includes("With no cloud connected it opens on a Connect screen for Cloudflare, Google Cloud, Azure, and AWS"));
  assert.ok(html.includes("Once one is connected it opens on live Inventory"));
  assert.ok(html.includes("saved in your operating system's keychain"));
  assert.ok(html.includes("A read-only window onto your inventory, cost, recommendations, and bills"));
  assert.ok(html.includes('id="faq-desktop"'));
});

test("desktop screenshot is a sized, described, optimized image", () => {
  const img = html.match(/<img src="\/desktop-connect\.webp"([^>]*)>/);
  assert.ok(img, "missing desktop screenshot");
  assert.ok(/ width="\d+"/.test(img[1]) && / height="\d+"/.test(img[1]));
  const alt = img[1].match(/ alt="([^"]+)"/);
  assert.ok(alt && alt[1].length > 40, "alt text");
  const bytes = readFileSync(new URL("../public/desktop-connect.webp", import.meta.url)).length;
  assert.ok(bytes < 300 * 1024, "screenshot is " + bytes + " bytes");
});

test("download section uses the v0.3.2 release, OS tabs, and the demo command", () => {
  const base = "https://github.com/AndrewGrayYouNeeK/Cloudripper/releases/download/v0.3.2";
  const files = [
    "cloudripper_0.3.2_darwin_amd64.tar.gz",
    "cloudripper_0.3.2_darwin_arm64.tar.gz",
    "cloudripper_0.3.2_linux_amd64.tar.gz",
    "cloudripper_0.3.2_linux_arm64.tar.gz",
    "cloudripper_0.3.2_windows_amd64.zip",
    "cloudripper_0.3.2_windows_arm64.zip",
    "checksums.txt",
    "cloudripper-desktop-macos.dmg",
    "cloudripper-desktop-macos.zip",
    "cloudripper-desktop-amd64-installer.exe",
    "cloudripper-desktop-arm64-installer.exe",
    "cloudripper-desktop-x86_64.AppImage",
    "cloudripper-desktop-aarch64.AppImage",
    "cloudripper-desktop_0.3.2_amd64.deb",
    "cloudripper-desktop_0.3.2_arm64.deb",
    "cloudripper-desktop-0.3.2-1.x86_64.rpm",
    "cloudripper-desktop-0.3.2-1.aarch64.rpm",
    "desktop-checksums.txt",
  ];
  for (const file of files) {
    assert.ok(html.includes(base + "/" + file), "missing " + file);
  }
  assert.equal(html.includes("/releases/latest/download/"), false);
  assert.equal(html.includes("A desktop app is coming soon."), false);
  assert.ok(html.includes("https://github.com/AndrewGrayYouNeeK/Cloudripper/releases/tag/v0.3.2"));
  // Only the v0.3.2 assets are linked; no other release version slips in.
  for (const url of html.match(/releases\/download\/[^/"]+/g)) {
    assert.equal(url, "releases/download/v0.3.2");
  }

  // Accessible OS tabs: one tablist, three tabs, three panels, labelled both ways.
  assert.equal(count(html, 'role="tablist"'), 1);
  assert.ok(html.includes('aria-label="Operating system"'));
  assert.equal((html.match(/<button type="button" role="tab"/g) || []).length, 3);
  assert.equal((html.match(/role="tabpanel"/g) || []).length, 3);
  for (const os of ["macos", "windows", "linux"]) {
    assert.ok(html.includes('id="tab-' + os + '" aria-controls="panel-' + os + '"'));
    assert.ok(html.includes('id="panel-' + os + '" aria-labelledby="tab-' + os + '"'));
  }
  assert.equal((html.match(/<button[^>]*aria-selected="true"/g) || []).length, 1);
  assert.ok(html.includes("ArrowRight") && html.includes("ArrowLeft") && html.includes("'Home'") && html.includes("'End'"));
  assert.ok(html.includes("navigator.userAgentData"));
  // Without JavaScript every panel is visible and the tab bar is hidden.
  assert.equal(/role="tabpanel"[^>]*\shidden/.test(html), false);
  assert.ok(html.includes(".os-tabs{display:none"));
  assert.ok(html.includes(".js .os-tabs{display:flex}"));
  assert.ok(html.includes(".js .arch-block{display:none}"));
  // CPU choice per OS.
  assert.equal(count(html, 'role="radiogroup"'), 3);

  // The desktop app leads: its showcase and downloads come before the CLI notes.
  assert.ok(html.indexOf('id="desktop-app"') < html.indexOf('id="tab-macos"'));
  assert.ok(html.indexOf('id="desktop-app"') < html.indexOf('id="cli-tool"'));
  for (const os of ["macos", "windows", "linux"]) {
    const panel = html.slice(html.indexOf('id="panel-' + os + '"'), html.indexOf("</section>", html.indexOf('id="panel-' + os + '"')));
    const desktopAt = panel.indexOf("<h4>Desktop app</h4>");
    const cliAt = panel.indexOf("<h4>Command-line tool");
    assert.ok(desktopAt >= 0 && cliAt > desktopAt, os + ": desktop downloads come before the CLI");
    assert.ok(panel.includes("cloudripper demo"), os + " shows the demo command");
  }
  assert.ok(html.includes("Download the desktop app"));
  assert.ok(html.includes('id="cli-tool"'));
  assert.ok(html.includes("The CLI archives are not the desktop app."));
  assert.ok(html.includes("which is documentation only"));
  assert.ok(html.includes("YouNeeK Death Terminal"));

  const windows = html.slice(html.indexOf('id="panel-windows"'), html.indexOf('id="panel-linux"'));
  const macos = html.slice(html.indexOf('id="panel-macos"'), html.indexOf('id="panel-windows"'));
  const linux = html.slice(html.indexOf('id="panel-linux"'), html.indexOf('id="cli-tool"'));
  assert.equal(windows.includes("sudo mv"), false);
  assert.equal(windows.includes("chmod +x"), false);
  assert.ok(windows.includes("curl.exe -LO"));
  assert.ok(windows.includes("Expand-Archive -Path .\\cloudripper_0.3.2_windows_amd64.zip -DestinationPath ."));
  assert.ok(windows.includes("More info, then Run anyway"));
  assert.equal(macos.includes("chmod +x"), false);
  assert.ok(macos.includes("xattr -d com.apple.quarantine ./cloudripper"));
  assert.ok(macos.includes("System Settings &gt; Privacy &amp; Security &gt; Open Anyway"));
  assert.ok(macos.includes("signed with a Developer ID Application certificate and notarized"));
  assert.ok(linux.includes("chmod +x ./cloudripper"));
  assert.equal(linux.includes("curl.exe"), false);
  assert.ok(linux.includes("sudo mv cloudripper /usr/local/bin/"));
  assert.ok(linux.includes("The desktop packages and CLI binaries are unsigned."));
  assert.ok(windows.includes("The installers and CLI binaries are unsigned."));

  assert.ok(html.includes("CloudRipper is a desktop app and a command-line tool for computers."));
  assert.ok(html.includes('id="copy-link"'));
  assert.ok(html.includes('id="share-link"'));
  assert.ok(html.includes("prefers-reduced-motion"));
  assert.equal(html.includes("/actions/"), false);
  assert.equal(html.includes("github.com/AndrewGrayYouNeeK/Cloudripper/suites"), false);
});

test("demo output and terminal recording stay", () => {
  const transcript = html.match(/<span data-demo-transcript>([\s\S]*?)<\/span>/);
  assert.ok(transcript, "missing captured demo transcript");
  assert.equal(transcript[1], demoOutput);
  assert.ok(transcript[1].startsWith("FICTIONAL SAMPLE DATA."));
  assert.ok(transcript[1].includes("Found 16 fictional resources:"));
  assert.ok(transcript[1].endsWith("Recommendations only. The demo does not apply changes."));
  assert.ok(html.includes('src="/demo.gif"'));
});

test("trademark footer and names stay", () => {
  assert.ok(html.includes("YouNeeK™ · © 2026 Andrew Gray"));
  assert.ok(html.includes("<title>YouNeeK™ CloudRipper™"));
  assert.ok(html.includes("YouNeeK™ <span>CloudRipper™</span>"));
});

test("waitlist form and call to action are unchanged", () => {
  for (const needle of ['id="waitlist"', 'id="wl"', 'id="wl-msg"', "Join the Pro waitlist", "Join the waitlist", "/api/waitlist", 'href="#waitlist"']) {
    assert.ok(html.includes(needle), "missing " + needle);
  }
});
