# Relay desktop packages

These packages contain the public standalone Relay. The private managed host is
not included. The approved blue Link logo is `relay-logo.png`; generate icon
containers with `swift scripts/generate-icons.swift` from the repository root.

## macOS 12+

`bash scripts/package-macos.sh` builds a universal Intel/Apple Silicon app and a
DMG. Drag OpenPlayX Relay into Applications and launch it. Its menu bar offers
Open management page, Start at login, Show logs and Quit Relay. Reopening returns
to the same local page without another transport instance.

State: `~/Library/Application Support/openplayx-relay`. Removing the app preserves
state; quit before replacing the application. CLI `desktop --no-browser --no-tray`
starts just the background service. Use `desktop --action stop` to stop it.

The script supports the same Developer ID/notarization bundle and CI signing
reference as Connector (`apple-macos-developer-id`). Without signing configuration
it makes an ad-hoc signed preview; CI supplies production signing and notarization.

## Windows 10/11 x64 and ARM64

Run `scripts/package-windows.ps1` with PowerShell, Go and Inno Setup 6.3+.
It builds per-user EXE installers and portable ZIPs. Start OpenPlayX Relay from the
Start menu or desktop shortcut. The native tray offers the same controls as macOS.
The installer offers optional login startup and preserves state on uninstall.
Windows packages are unsigned, matching the current Connector distribution.

State: `%APPDATA%\openplayx-relay`. The directory ACL is limited to the current
Windows user and SYSTEM. Configurations are never bundled in installers.

## Local administration and network transport

The browser page uses a random loopback HTTP port and a short-lived, single-use
launch credential from private OS-user state. Native controls use a separate local
owner credential. Browser writes still require a session and CSRF token.
The desktop shell neither links a platform account nor calls the managed API.

Configure Relay through its existing standalone manager (TLS, ingress, identities,
FRP mappings and access rules). Fresh installs do not expose a public transport
until configuration is saved and applied. Public TLS sharing forwards only the
configured proxy SNI; the desktop management page stays loopback-only. Desktop
startup runs as the signed-in user; the existing Linux systemd installer is separate.

Build targets: `build-macos-desktop`, `build-windows-desktop`. Release publication
and deployment remain explicit operations.
