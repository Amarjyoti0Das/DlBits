#ifndef AppVersion
  #define AppVersion "0.1.0"
#endif
#ifndef SourceDir
  #define SourceDir "..\..\..\flutter\build\windows\x64\runner\Release"
#endif
#ifndef OutputDir
  #define OutputDir "..\..\..\flutter\build\windows\x64\runner"
#endif
#ifndef OutputBaseFilename
  #define OutputBaseFilename "dlbits-gui_" + AppVersion + "_windows_amd64-setup"
#endif
#ifndef InnoArch
  #define InnoArch "x64compatible"
#endif

[Setup]
AppId={{7A9B4C2D-3E8F-4F1A-9C5D-6B2E8A4F1C3D}
AppName=DlBits
AppVersion={#AppVersion}
DefaultDirName={autopf}\DlBits
DefaultGroupName=DlBits
SetupIconFile=app_icon.ico
UninstallDisplayIcon={app}\dlbits.exe
OutputDir={#OutputDir}
OutputBaseFilename={#OutputBaseFilename}
Compression=lzma2
SolidCompression=yes
ArchitecturesAllowed={#InnoArch}
ArchitecturesInstallIn64BitMode={#InnoArch}
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
WizardStyle=modern

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\DlBits"; Filename: "{app}\dlbits.exe"
Name: "{autodesktop}\DlBits"; Filename: "{app}\dlbits.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\dlbits.exe"; Description: "{cm:LaunchProgram,DlBits}"; Flags: nowait postinstall skipifsilent
