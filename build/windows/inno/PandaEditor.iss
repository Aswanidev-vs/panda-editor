; Panda Editor Windows installer (Inno Setup 6)
; Build with:
;   iscc /DAppVersion=3.0.0 build/windows/inno/PandaEditor.iss

#ifndef AppVersion
  #define AppVersion "3.0.0"
#endif

#ifndef SourceDir
  #define SourceDir "..\..\..\bin"
#endif

[Setup]
AppId={{B7C5D2E4-1F3A-4A9C-8B2E-7D9C1E2F3A4B}
AppName=Panda Editor
AppVersion={#AppVersion}
AppVerName=Panda Editor {#AppVersion}
AppPublisher=Aswanidev
AppPublisherURL=https://github.com/Aswanidev-vs/panda-editor
AppSupportURL=https://github.com/Aswanidev-vs/panda-editor/issues
AppUpdatesURL=https://github.com/Aswanidev-vs/panda-editor/releases
DefaultDirName={autopf}\Panda Editor
DefaultGroupName=Panda Editor
DisableProgramGroupPage=yes
WizardStyle=modern dynamic
Compression=lzma2
SolidCompression=yes
OutputDir={#SourceDir}
OutputBaseFilename=Panda-Editor-Setup-{#AppVersion}
UninstallDisplayIcon={app}\panda-editor.exe
SetupIconFile=..\..\icon.ico
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
CloseApplications=force
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Additional shortcuts:"
Name: "cli"; Description: "Add the panda terminal editor to PATH"; GroupDescription: "CLI:"; Flags: unchecked

[Files]
Source: "{#SourceDir}\panda-editor.exe"; DestDir: "{app}"; DestName: "panda-editor.exe"; Flags: ignoreversion
Source: "{#SourceDir}\panda.exe"; DestDir: "{app}"; DestName: "panda.exe"; Flags: ignoreversion skipifsourcedoesntexist
Source: "{#SourceDir}\panda"; DestDir: "{app}"; DestName: "panda"; Flags: ignoreversion skipifsourcedoesntexist

[Icons]
Name: "{group}\Panda Editor"; Filename: "{app}\panda-editor.exe"
Name: "{autodesktop}\Panda Editor"; Filename: "{app}\panda-editor.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\panda-editor.exe"; Description: "Launch Panda Editor"; Flags: nowait postinstall skipifsilent

[Code]
procedure CurStepChanged(CurStep: TSetupStep);
var
  Key: string;
  PathValue: string;
begin
  if CurStep = ssPostInstall then
  begin
    if IsTaskSelected('cli') then
    begin
      Key := 'Environment';
      if not RegKeyExists(HKCU, Key) then
        RegCreateKey(HKCU, Key);
      RegQueryStringValue(HKCU, Key, 'Path', PathValue);
      if Pos(ExpandConstant('{app}'), PathValue) = 0 then
      begin
        if PathValue = '' then
          PathValue := ExpandConstant('{app}')
        else
          PathValue := PathValue + ';' + ExpandConstant('{app}');
        RegWriteStringValue(HKCU, Key, 'Path', PathValue);
      end;
    end;
  end;
end;