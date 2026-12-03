; Inno Setup 6.3+. Per-user installation; settings and bindings survive uninstall.
#ifndef AppVersion
 #error AppVersion is required
#endif
#ifndef Architecture
 #define Architecture "amd64"
#endif
[Setup]
AppId={{07A9783E-BAA4-4DC2-A1E4-A2B93A28B61E}
AppName=OpenPlayX Relay
AppVersion={#AppVersion}
AppPublisher=OpenPlayX
AppPublisherURL=https://openplayx.com
AppSupportURL=https://github.com/openplayx/openplayx-relay/issues
DefaultDirName={localappdata}\Programs\OpenPlayX Relay
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
#if Architecture == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#else
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
OutputDir={#OutputDir}
OutputBaseFilename={#OutputBaseFilename}
SetupIconFile={#SetupIconFile}
UninstallDisplayIcon={app}\app_icon.ico
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
LicenseFile={#SourceDir}\COPYING
AppMutex=Local\OpenPlayXRelay
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; Flags: unchecked
Name: "startup"; Description: "Start Relay in the background when I sign in"; Flags: unchecked

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{userprograms}\OpenPlayX Relay"; Filename: "{app}\OpenPlayX Relay.exe"; IconFilename: "{app}\app_icon.ico"
Name: "{userdesktop}\OpenPlayX Relay"; Filename: "{app}\OpenPlayX Relay.exe"; IconFilename: "{app}\app_icon.ico"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "OpenPlayXRelay"; ValueData: """{app}\OpenPlayX Relay.exe"" --no-browser"; Tasks: startup; Flags: uninsdeletevalue

[Run]
Filename: "{app}\OpenPlayX Relay.exe"; Description: "{cm:LaunchProgram,OpenPlayX Relay}"; Flags: nowait postinstall skipifsilent
