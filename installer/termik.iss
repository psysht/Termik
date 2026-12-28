#ifndef MyAppVersion
  #define MyAppVersion "0.8.1-beta"
#endif

#ifndef MyAppOutputDir
  #define MyAppOutputDir "..\dist"
#endif

#ifndef MyAppOutputBaseFilename
  #define MyAppOutputBaseFilename "Termik-v" + MyAppVersion + "-windows-amd64-setup"
#endif

[Setup]
AppId={{8F9C3E51-6D42-4D9E-A3A5-7B2C18E4109A}
AppName=Termik
AppVersion={#MyAppVersion}
AppVerName=Termik {#MyAppVersion}
AppPublisher=Termik
AppPublisherURL=https://github.com/psysht/Termik
AppSupportURL=https://github.com/psysht/Termik/issues
AppUpdatesURL=https://github.com/psysht/Termik/releases
#if VER >= EncodeVer(6,3,0,0)
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#else
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
#endif
DefaultDirName={autopf}\Termik
DefaultGroupName=Termik
DisableProgramGroupPage=yes
PrivilegesRequired=admin
PrivilegesRequiredOverridesAllowed=dialog commandline
OutputDir={#MyAppOutputDir}
OutputBaseFilename={#MyAppOutputBaseFilename}
SetupIconFile=..\build\windows\icon.ico
UninstallDisplayIcon={app}\termik.exe
UninstallDisplayName=Termik
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
LicenseFile=..\LICENSE.txt
CloseApplications=force

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"
Name: "autostart"; Description: "Запускать Termik при входе в Windows (свёрнутым в системный трей)"; GroupDescription: "Автозапуск:"; Flags: unchecked

[Files]
Source: "..\build\bin\termik.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\README.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion

[UninstallDelete]
Type: files; Name: "{app}\.installed"

[Icons]
Name: "{autoprograms}\Termik"; Filename: "{app}\termik.exe"
Name: "{autodesktop}\Termik"; Filename: "{app}\termik.exe"; Tasks: desktopicon

[Registry]
Root: HKA; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "Termik"; ValueData: """{app}\termik.exe"" --minimized"; Flags: uninsdeletevalue; Tasks: autostart

[Run]
Filename: "{app}\termik.exe"; Description: "{cm:LaunchProgram,Termik}"; Flags: nowait postinstall skipifsilent runasoriginaluser

[Code]
const
  WebView2ClientKey = 'Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}';
  WebView2BootstrapUrl = 'https://go.microsoft.com/fwlink/p/?LinkId=2124703';

var
  DownloadPage: TDownloadWizardPage;

function HasValidPv(RootKey: Integer; const SubKey: String): Boolean;
var
  Pv: String;
begin
  Result := RegQueryStringValue(RootKey, SubKey, 'pv', Pv) and (Pv <> '') and (Pv <> '0.0.0.0');
end;

function IsWebView2Installed: Boolean;
begin
  Result :=
    HasValidPv(HKLM32, WebView2ClientKey) or
    HasValidPv(HKLM64, WebView2ClientKey) or
    HasValidPv(HKCU, WebView2ClientKey);
end;

procedure InitializeWizard;
begin
  DownloadPage := CreateDownloadPage(
    SetupMessage(msgWizardPreparing),
    'Установка компонента Microsoft Edge WebView2 Runtime...',
    nil
  );
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  BootstrapperPath: String;
  ResultCode: Integer;
begin
  Result := '';
  if IsWebView2Installed then
    Exit;

  DownloadPage.Clear;
  DownloadPage.Add(WebView2BootstrapUrl, 'MicrosoftEdgeWebview2Setup.exe', '');
  DownloadPage.Show;
  try
    try
      DownloadPage.Download;
    except
      if DownloadPage.AbortedByUser then
        Result := 'Загрузка Microsoft Edge WebView2 Runtime отменена.'
      else
        Result := 'Не удалось загрузить Microsoft Edge WebView2 Runtime. ' + AddPeriod(GetExceptionMessage);
      Exit;
    end;
  finally
    DownloadPage.Hide;
  end;

  BootstrapperPath := ExpandConstant('{tmp}\MicrosoftEdgeWebview2Setup.exe');
  if not Exec(BootstrapperPath, '/silent /install', '', SW_HIDE, ewWaitUntilTerminated, ResultCode) then
    Result := 'Не удалось запустить установщик Microsoft Edge WebView2 Runtime. ' + AddPeriod(SysErrorMessage(ResultCode))
  else if ResultCode <> 0 then
    Result := Format('Установка Microsoft Edge WebView2 Runtime завершилась с ошибкой. Код 0x%.8x.', [ResultCode])
  else if not IsWebView2Installed then
    Result := 'После установки Microsoft Edge WebView2 Runtime не обнаружен.';

  if Result <> '' then
    Result := Result + #13#10 + 'Установите Microsoft Edge WebView2 Runtime вручную с сайта Microsoft и повторите установку Termik.';
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
  begin
    SaveStringToFile(ExpandConstant('{app}\.installed'), 'installed' + #13#10, False);
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  DataDir: String;
begin
  if CurUninstallStep = usPostUninstall then
  begin
    DataDir := ExpandConstant('{userappdata}\Termik');
    if (not UninstallSilent) and DirExists(DataDir) then
    begin
      if MsgBox(
        'Удалить также пользовательские данные Termik (зашифрованную базу подключений и логи сессий) из папки:' + #13#10 + DataDir + '?',
        mbConfirmation,
        MB_YESNO or MB_DEFBUTTON2
      ) = IDYES then
      begin
        DelTree(DataDir, True, True, True);
      end;
    end;
  end;
end;
