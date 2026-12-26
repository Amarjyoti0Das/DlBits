#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif
#ifndef SourceDir
  #define SourceDir "..\..\..\dist\gui\windows\amd64"
#endif
#ifndef OutputDir
  #define OutputDir "..\..\..\dist"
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
