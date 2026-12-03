import AppKit
import Foundation
import Darwin

// The menu bar shell owns no network credentials: all privileged operations use
// the bundled core and its OS-user-only desktop record over authenticated loopback.
@MainActor
final class RelayMenu: NSObject, NSApplicationDelegate {
    let core = Bundle.main.bundleURL.appendingPathComponent("Contents/MacOS/openplayx-relay")
    let launchArgs = Array(CommandLine.arguments.dropFirst())
    let chinese = Locale.preferredLanguages.first?.hasPrefix("zh") == true
    var statusItem: NSStatusItem!
    var statusLine: NSMenuItem!
    var startup: NSMenuItem!
    var quitItem: NSMenuItem!
    var timer: Timer?
    var polling = false
    var stopping = false
    var ready = false
    var lockFD: Int32 = -1
    var directory: URL {
        if let option = launchArgs.first(where: { $0.hasPrefix("--config-dir=") }) { return URL(fileURLWithPath: String(option.dropFirst("--config-dir=".count))) }
        if let i = launchArgs.firstIndex(of: "--config-dir"), i + 1 < launchArgs.count {
            return URL(fileURLWithPath: launchArgs[i+1])
        }
        return FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Library/Application Support/openplayx-relay")
    }
    var controlArgs: [String] { ["--config-dir", directory.path] }
    func text(_ english: String, _ chinese: String) -> String { self.chinese ? chinese : english }
    func runCore(_ args: [String], done: @escaping @MainActor @Sendable (Int32, String) -> Void) {
        let coreURL = core
        DispatchQueue.global(qos: .utility).async {
            let process = Process(), pipe = Pipe()
            process.executableURL = coreURL; process.arguments = ["desktop"] + args
            process.standardOutput = pipe; process.standardError = pipe
            var code: Int32 = 1, output = ""
            do {
                try process.run()
                output = String(data: pipe.fileHandleForReading.readDataToEndOfFile(), encoding: .utf8) ?? ""
                process.waitUntilExit(); code = process.terminationStatus
            } catch { output = error.localizedDescription }
            let result = (code, output.trimmingCharacters(in: .whitespacesAndNewlines))
            DispatchQueue.main.async { done(result.0, result.1) }
        }
    }
    func action(_ name: String, done: @escaping @MainActor @Sendable (Int32, String) -> Void) {
        runCore(controlArgs + ["--action", name], done: done)
    }
    func applicationDidFinishLaunching(_ notification: Notification) {
        do { try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true) }
        catch { showError(error.localizedDescription); NSApp.terminate(nil); return }
        lockFD = Darwin.open(directory.appendingPathComponent(".tray-lock").path, O_CREAT | O_RDWR, S_IRUSR | S_IWUSR)
        guard lockFD >= 0, flock(lockFD, LOCK_EX | LOCK_NB) == 0 else {
            if launchArgs.contains("--no-browser") { NSApp.terminate(nil); return }
            action("open") { code, output in if code != 0 { self.showError(output) }; NSApp.terminate(nil) }
            return
        }
        statusItem = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
        let image = NSImage(contentsOf: Bundle.main.url(forResource: "status-icon", withExtension: "png")!)
        image?.size = NSSize(width: 20, height: 20); image?.isTemplate = false
        statusItem.button?.image = image
        statusItem.button?.toolTip = "OpenPlayX Relay"
        let menu = NSMenu()
        menu.addItem(withTitle: "OpenPlayX Relay", action: nil, keyEquivalent: "")
        statusLine = menu.addItem(withTitle: text("Starting…", "正在启动…"), action: nil, keyEquivalent: "")
        menu.addItem(withTitle: "v" + (Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? ""), action: nil, keyEquivalent: "")
        menu.addItem(.separator())
        let open = menu.addItem(withTitle: text("Open management page", "打开管理页面"), action: #selector(openPage), keyEquivalent: ""); open.target = self
        startup = menu.addItem(withTitle: text("Start at login", "登录时启动"), action: #selector(toggleStartup), keyEquivalent: ""); startup.target = self
        let logs = menu.addItem(withTitle: text("Show logs", "查看日志"), action: #selector(showLogs), keyEquivalent: ""); logs.target = self
        menu.addItem(.separator())
        quitItem = menu.addItem(withTitle: text("Quit Relay", "退出 Relay"), action: #selector(quit), keyEquivalent: "q"); quitItem.target = self
        statusItem.menu = menu
        runCore(launchArgs + ["--no-browser", "--no-tray"]) { code, output in
            guard code == 0 else { self.showError(output); NSApp.terminate(nil); return }
            self.ready = true
            if !self.launchArgs.contains("--no-browser") { self.openPage() }
            self.poll()
            self.timer = Timer.scheduledTimer(withTimeInterval: 3, repeats: true) { _ in Task { @MainActor in self.poll() } }
        }
        refreshStartup()
    }
    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool { if ready { openPage() }; return false }
    func poll() {
        guard ready && !polling && !stopping else { return }; polling = true
        action("status") { code, output in
            self.polling = false
            if code != 0 {
                self.statusLine.title = self.text("Service unavailable", "服务不可用")
                if !FileManager.default.fileExists(atPath: self.directory.appendingPathComponent("desktop.json").path) { NSApp.terminate(nil) }
                return
            }
            let data = output.data(using: .utf8) ?? Data()
            let state = (try? JSONSerialization.jsonObject(with: data)) as? [String: Any]
            let titles = ["ready": self.text("Transport ready", "传输服务已就绪"), "unconfigured": self.text("Configuration needed", "等待配置"), "connecting": self.text("Connecting…", "正在连接…"), "error": self.text("Connection needs attention", "连接异常，请检查")]
            self.statusLine.title = titles[state?["state"] as? String ?? ""] ?? self.text("Service unavailable", "服务不可用")
            self.statusItem.button?.toolTip = "OpenPlayX Relay · " + self.statusLine.title
        }
    }
    func refreshStartup() {
        action("startup-status") { code, output in
            guard code == 0, let data = output.data(using: .utf8), let value = (try? JSONSerialization.jsonObject(with: data)) as? [String: Any] else { return }
            self.startup.state = value["enabled"] as? Bool == true ? .on : .off
        }
    }
    @objc func openPage() { action("open") { code, output in if code != 0 { self.showError(output) } } }
    @objc func toggleStartup() {
        startup.isEnabled = false
        action(startup.state == .on ? "startup-disable" : "startup-enable") { code, output in
            self.startup.isEnabled = true
            if code != 0 { self.showError(output) }; self.refreshStartup()
        }
    }
    @objc func showLogs() { NSWorkspace.shared.activateFileViewerSelecting([directory.appendingPathComponent("desktop.log")]) }
    @objc func quit() {
        guard !stopping else { return }; stopping = true; quitItem.isEnabled = false
        statusLine.title = text("Stopping…", "正在停止…")
        action("stop") { code, output in
            if code == 0 { NSApp.terminate(nil) }
            else { self.stopping = false; self.quitItem.isEnabled = true; self.showError(output) }
        }
    }
    func applicationWillTerminate(_ notification: Notification) { timer?.invalidate(); if lockFD >= 0 { Darwin.close(lockFD) } }
    func showError(_ message: String) {
        let alert = NSAlert(); alert.messageText = "OpenPlayX Relay"; alert.informativeText = message
        alert.alertStyle = .warning; alert.addButton(withTitle: text("OK", "好")); NSApp.activate(ignoringOtherApps: true); alert.runModal()
    }
}
let application = NSApplication.shared
application.setActivationPolicy(.accessory)
let delegate = RelayMenu()
application.delegate = delegate
application.run()
