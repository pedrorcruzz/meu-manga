; Instalador do Meu Mangá para Windows 10/11 (Inno Setup 6)
;
; Instala só para o usuário (sem pedir administrador) na pasta do app,
; %LOCALAPPDATA%\MeuManga, a mesma onde ficam o banco (SQLite), o log e a
; sessão. Gerado pelo scripts/package.sh; variáveis via /D:
;   AppVersion    — ex.: 0.2.7 (ou 0.0.0-ci)
;   AppNumVersion — só números, para os metadados do .exe (ex.: 0.2.7)
;   BinaryPath — o MeuManga.exe compilado
;   ArtDir     — pasta com as imagens do assistente (go run ./cmd/wizardart)
;   RootDir    — raiz do repositório (ícone e licença)

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef AppNumVersion
  #define AppNumVersion "0.0.0"
#endif
#ifndef RootDir
  #define RootDir "..\.."
#endif
#ifndef BinaryPath
  #define BinaryPath RootDir + "\dist\work\MeuManga.exe"
#endif
#ifndef ArtDir
  #define ArtDir RootDir + "\dist\work\wizard"
#endif

#define AppName "Meu Mangá"
; o mesmo GUID do AppId (lá com a chave dobrada, que o Inno exige)
#define AppGuid "{C57B6917-4309-4B9A-906A-B22B90284916}"
#define AppExe "MeuManga.exe"
#define AppURL "https://github.com/pedrorcruzz/meu-manga"

[Setup]
AppId={{C57B6917-4309-4B9A-906A-B22B90284916}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher=Pedro Rosa
AppPublisherURL={#AppURL}
AppSupportURL={#AppURL}/issues
AppUpdatesURL={#AppURL}/releases
AppCopyright=© 2026 Pedro Rosa · Licença MIT
VersionInfoVersion={#AppNumVersion}
VersionInfoProductName={#AppName}
VersionInfoDescription=Instalador do {#AppName}
VersionInfoCompany=Pedro Rosa

; pasta do app = pasta de dados (programa, banco, log e sessão juntos)
DefaultDirName={localappdata}\MeuManga
DisableDirPage=yes
DisableProgramGroupPage=yes
DefaultGroupName={#AppName}
PrivilegesRequired=lowest
MinVersion=10.0
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

LicenseFile={#RootDir}\LICENSE
SetupIconFile={#RootDir}\app\backend\assets\icon.ico
UninstallDisplayIcon={app}\{#AppExe}
UninstallDisplayName={#AppName}
WizardStyle=modern
WizardSizePercent=110
WizardImageFile={#ArtDir}\wizard-large-100.bmp,{#ArtDir}\wizard-large-150.bmp,{#ArtDir}\wizard-large-200.bmp
WizardSmallImageFile={#ArtDir}\wizard-small-100.bmp,{#ArtDir}\wizard-small-150.bmp,{#ArtDir}\wizard-small-200.bmp
WizardImageStretch=no

; o app aberto é encerrado pelo [Code] (do jeito certo, pelo próprio app)
CloseApplications=no
RestartApplications=no

OutputDir={#RootDir}\dist
OutputBaseFilename=MeuManga-{#AppVersion}-windows-x64-setup
Compression=lzma2/ultra64
SolidCompression=yes

[Languages]
Name: "brazilianportuguese"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"

[Messages]
brazilianportuguese.WelcomeLabel1=Bem-vindo ao {#AppName}
brazilianportuguese.WelcomeLabel2=Este assistente vai instalar o {#AppName} {#AppVersion} no seu computador.%n%nBusque, baixe e monte volumes dos seus mangás, prontos para o leitor ou para o Kindle.%n%nNão precisa de administrador: o app fica na sua pasta de usuário.
brazilianportuguese.FinishedHeadingLabel=Tudo pronto!
brazilianportuguese.FinishedLabel=O {#AppName} foi instalado. Ele abre no navegador e fica com um ícone na bandeja do sistema (perto do relógio), de onde você reabre o app ou sai.

[CustomMessages]
brazilianportuguese.DesktopIcon=Criar atalho na Área de &Trabalho
brazilianportuguese.ShortcutsGroup=Atalhos:
brazilianportuguese.Launch=Abrir o {#AppName} agora
brazilianportuguese.AlreadyInstalled=O {#AppName} %1 já está instalado neste computador.%n%nInstalar o {#AppName} {#AppVersion} por cima? O histórico, as configurações e a sessão salva são mantidos.
brazilianportuguese.SameInstalled=O {#AppName} {#AppVersion} já está instalado neste computador.%n%nInstalar de novo por cima? O histórico, as configurações e a sessão salva são mantidos.
brazilianportuguese.DeleteData=Apagar também o histórico de downloads, as configurações e a sessão salva?%n%nOs mangás que você baixou NÃO serão apagados.

[Tasks]
Name: "desktopicon"; Description: "{cm:DesktopIcon}"; GroupDescription: "{cm:ShortcutsGroup}"

[Files]
Source: "{#BinaryPath}"; DestDir: "{app}"; DestName: "{#AppExe}"; Flags: ignoreversion

[Icons]
Name: "{userprograms}\{#AppName}"; Filename: "{app}\{#AppExe}"; Comment: "Busque, baixe e monte volumes de mangá"
Name: "{userdesktop}\{#AppName}"; Filename: "{app}\{#AppExe}"; Comment: "Busque, baixe e monte volumes de mangá"; Tasks: desktopicon

[Run]
Filename: "{app}\{#AppExe}"; Description: "{cm:Launch}"; Flags: postinstall nowait skipifsilent

[UninstallDelete]
; o atalho pode ter sido (re)criado pela bandeja: some junto com o app
Type: files; Name: "{userdesktop}\{#AppName}.lnk"

[UninstallRun]
Filename: "{app}\{#AppExe}"; Parameters: "--quit"; Flags: runhidden waituntilterminated; RunOnceId: "QuitApp"

[Code]
// closeRunningApp pede para o Meu Mangá aberto encerrar pelo próprio app
// (MeuManga.exe --quit chama o mesmo "Encerrar" da interface) e, se ainda
// sobrar processo, força. Usa o .exe novo, extraído para a pasta temporária,
// que sabe encerrar qualquer versão anterior.
procedure CloseRunningApp();
var
  ResultCode: Integer;
begin
  ExtractTemporaryFile('{#AppExe}');
  Exec(ExpandConstant('{tmp}\{#AppExe}'), '--quit', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec('taskkill.exe', '/F /IM {#AppExe}', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
end;

// InstalledVersion lê a versão já instalada (a mesma entrada que o Windows
// mostra em "Aplicativos instalados"), ou '' se não houver.
function InstalledVersion(): String;
var
  Key: String;
begin
  Result := '';
  Key := 'Software\Microsoft\Windows\CurrentVersion\Uninstall\{#AppGuid}_is1';
  if not RegQueryStringValue(HKCU, Key, 'DisplayVersion', Result) then
    RegQueryStringValue(HKLM, Key, 'DisplayVersion', Result);
end;

// InitializeSetup: se já tem uma versão instalada, avisa qual é e pergunta se
// pode sobrescrever. "Não" fecha o instalador sem mexer em nada.
function InitializeSetup(): Boolean;
var
  Old, Msg: String;
begin
  Result := True;
  Old := InstalledVersion();
  if (Old = '') or WizardSilent() then
    exit;
  if Old = '{#AppVersion}' then
    Msg := CustomMessage('SameInstalled')
  else
    Msg := FmtMessage(CustomMessage('AlreadyInstalled'), [Old]);
  Result := MsgBox(Msg, mbConfirmation, MB_YESNO) = IDYES;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  CloseRunningApp();
  Result := '';
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usPostUninstall then
  begin
    if UninstallSilent() then
      exit;
    if MsgBox(CustomMessage('DeleteData'), mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
      DelTree(ExpandConstant('{localappdata}\MeuManga'), True, True, True);
  end;
end;
