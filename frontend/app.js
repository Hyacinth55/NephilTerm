import {
  WaitForBridge,
  GetState,
  SaveSettings,
  SaveStore,
  SetProfileSecret,
  ConnectProfile,
  ConnectProfileWithSecret,
  ReconnectSession,
  ReconnectSessionWithSecret,
  AnswerSSHQuestion,
  WriteTerminal,
  ResizeTerminal,
  CloseSession,
  EnableExitDialog,
  ExitDialogShown,
  RespondExitDialog,
  StartLocal,
  ExportConnectionsDialog,
  PickImportFile,
  PreviewImportPath,
  ImportFromPath,
  ImportConfirmedReplacement,
  SftpList,
  TerminalWorkingDir,
  SftpPreviewTransfer,
  SftpBatchTransfer,
  PickFolder,
  PickOpenFiles,
  PickOpenFolders,
  ReadClipboardText,
  SftpDelete,
  SftpRename,
  SftpChmod,
  PickSaveFile,
  SaveTerminalOutput,
  PickKeyFile,
  PrivateKeyNeedsPassphrase,
  PickLogFolder,
  GetAppInfo,
  OpenProjectRepository,
  GetLicenseNotices,
  TestProfileDraft,
  EventsOn,
} from "./backend.js";

const I18N = {
  ru: {
    menuSession: "Сессия", menuView: "Вид", menuSettings: "Настройки", menuAbout: "О программе", licenses: "Лицензии", projectRepository: "Репозиторий проекта",
    menuPowershell: "PowerShell", menuCmd: "CMD", menuReconnect: "Переподключить",
    menuLocalHint: "Локальный терминал на этом компьютере",
    newConnection: "Новое подключение", import: "Импорт", export: "Экспорт",
    importTitle: "Импорт подключений",
    importFormatsHint: "Файлы: NephilTerm JSON, PuTTY (.reg), MobaXterm (.ini). Пароли не импортируются.",
    importReplace: "Заменить весь список",
    importAppend: "Дописать к существующим",
    importDupHint: "Если хост, порт и пользователь совпадают:",
    importDupAsk: "Спросить при импорте",
    importDupSkip: "Пропустить дубликаты",
    importDupAdd: "Добавить как отдельные профили",
    importDupOverwrite: "Перезаписать существующие",
    importDupTitle: "Найдены совпадения",
    importPickFile: "Выбрать файл…",
    importDone: "Импорт",
    importPreview: "Файл: {fmt}, серверов: {n}",
    importReplaceWarning: "Заменить весь список серверов?\nБудет удалено: {old}. Будет импортировано: {new}.\nСохранённые пароли и пароли ключей существующих подключений будут удалены. Импорт не восстанавливает пароли.",
    importInvalidJSON: "Файл не является корректным экспортом NephilTerm.",
    importPreviewChanged: "Файл или список серверов изменился. Выберите файл заново и проверьте данные.",
    importDupPrompt: "Совпадений с уже сохранёнными: {n}. Что сделать?",
    togglePanel: "Свернуть панель", panelLeft: "Панель слева", panelRight: "Панель справа", showServers: "Список серверов",
    panelServers: "Серверы", panelSftp: "SFTP", addServer: "Добавить", addFolder: "Папка",
    welcomeTitle: "Сохранённые серверы", welcomeHint: "Дважды щёлкните — подключение. Правый клик — изменить.",
    searchPlaceholder: "Поиск…", settingsTitle: "Настройки", stabGeneral: "Общие", stabTerminal: "Терминал", stabSession: "Сессия", stabKeys: "Клавиши",
    language: "Язык", theme: "Тема", termTheme: "Цвета терминала", themeDark: "Тёмная", themeLight: "Светлая", termClassic: "Классический",
    fontSize: "Размер шрифта", fontFamily: "Шрифт", logDir: "Папка логов", logEnable: "Записывать логи сессий",
    secAppearance:"Внешний вид", secConfirmations:"Подтверждения", secColorScheme:"Схема", secConnection:"Подключение", secLogs:"Журнал сессии", secHotkeys:"Горячие клавиши", secServerStyle:"Оформление сервера", serverStyle:"Использовать оформление сервера", serverColors:"Цвета", serverBold:"Жирное выделение", serverQuestion:"Вопрос сервера", serverQuestionAnswer:"Ответ", serverQuestionHint:"На этот вопрос пароль не подставляется автоматически.", useConnectionPassword:"Использовать пароль подключения", answer:"Ответить", interactiveCancelled:"Вход отменён", interactiveUnsupported:"Сервер запросил неподдерживаемый способ интерактивного входа.", interactiveTimeout:"Время ожидания ответа истекло.", secretReadFailure:"Не удалось прочитать защищённое хранилище паролей.", logWarning:"Включить запись логов для новых сессий?\n\nВ текстовые файлы могут попасть пароли и токены из команд, содержимое файлов конфигурации и закрытых ключей, если они отображаются в терминале. Логи не шифруются. Скрытый ввод паролей не записывается отдельно. Храните логи в личной защищённой папке.",
    logHint: "Один файл на сессию: имя_сервера_дата.log, UTF-8. По умолчанию — папка logs рядом с NephilTerm.exe.",
    logTimingHint: "После сохранения выключение останавливает запись во всех открытых сессиях. Включение действует для новых сессий.",
    keepAlive: "KeepAlive (сек; 0 — выкл.)", keepAliveHint:"Общий интервал для новых и повторных подключений.", stopClose:"закрыть вкладку", stopReconnect:"подключиться снова", stopSave:"сохранить текст терминала в файл", stopRestarting:"Переподключение…", stopSaved:"Текст терминала сохранён", stopSaveError:"Не удалось сохранить текст терминала", panelSide: "Панель",
    sideRight: "Справа", sideLeft: "Слева", save: "Сохранить", cancel: "Отмена", close: "Закрыть", yes: "Да", browse: "Обзор…",
    serverEditor: "Подключение", connected: "Подключено", disconnected: "Отключено", error: "Ошибка",
    refresh: "Обновить", upload: "Загрузить файл", download: "Скачать", delete: "Удалить", uploadFolder:"Загрузить папку", downloadFolder:"Скачать папку", folderScan:"Подсчёт содержимого…", folderTransfer:"Передача папки", folderMerge:"Папка уже существует. Объединить папки и заменить совпадающие файлы? Остальные файлы не удаляются.", folderComplete:"Передача завершена", folderIncomplete:"Передача не завершена. Уже переданные файлы сохранены.", folderFiles:"Файлов", folderDirs:"Папок", folderSkipped:"Пропущено ссылок и специальных файлов",
    srvName: "Имя", srvHost: "Хост", srvPort: "Порт", srvUser: "Пользователь", srvFolder: "Группа",
    srvAuth: "Вход", authPass: "Пароль", authKey: "Ключ", srvPassword: "Пароль", srvKey: "Файл ключа",
    passKeep: "Пусто — не менять",
    secMain: "Основное", secSSH: "SSH", testConn: "Проверить",
    hkSearch: "Поиск сервера", hkNewConn: "Новое подключение", hkReconnect: "Переподключить", hkCloseTab: "Закрыть вкладку", hkNextTab: "Следующая вкладка", hkPrevTab: "Предыдущая вкладка", hkCollision: "Комбинация уже используется",
    ctxConnect: "Подключить", ctxEdit: "Изменить", ctxDelete: "Удалить", ctxRename: "Переименовать", ctxChmod: "Права", ctxDownload: "Скачать",
    colName: "Имя", colSize: "Размер", colDate: "Изменён", emptyServers: "Нет серверов — «Добавить».",
    allFolders: "Все", confirmDelete: "Удалить?", confirmDeleteFile: "Удалить файл?", confirmDeleteFolder: "Удалить папку?", confirmDeleteFiles: "Удалить выбранные файлы?", confirmDeleteFolders: "Удалить выбранные папки?", confirmDeleteMixed: "Удалить выбранные файлы и папки?", ready: "Готов",
    folderPrompt: "Имя папки", testOk: "Подключение OK", testFail: "Ошибка", operationWorking:"Выполнение операции…", operationComplete:"Операция завершена",
    confirmCloseSessionSetting:"Подтверждать закрытие сессий", confirmExitSetting:"Подтверждать выход из программы", confirmPasteSetting:"Подтверждать вставку в терминал", confirmPasteHint:"Предупреждать при переносе строки или вставке более 500 символов.", pasteWarning:"Вставить текст в терминал?", pasteCount:"Символов", pasteNewline:"Текст содержит Enter (перенос строки) и может выполнить команды на сервере.", clipboardFailure:"Не удалось получить или изменить буфер обмена", confirmCloseSession:"Закрыть сессию",closeSessionTitle:"Закрытие сессии",closeSessionHint:"Работа сессии будет завершена.",exitTitle:"Выход из программы",exitHint:"Все открытые сессии будут завершены.",
    termBackground:"Фон терминала", termForeground:"Цвет текста", schemeDefault:"Из цветовой схемы",
    colorBlack:"Чёрный", colorWhite:"Белый", bgGraphite:"Графитовый", bgNavy:"Тёмно-синий", bgWarm:"Тёплый серый", fgGray:"Мягкий серый", fgGreen:"Приглушённый зелёный", fgAmber:"Янтарный",
  },
  en: {
    menuSession: "Session", menuView: "View", menuSettings: "Settings", menuAbout: "About", licenses: "Licenses", projectRepository: "Project repository",
    menuPowershell: "PowerShell", menuCmd: "CMD", menuReconnect: "Reconnect",
    menuLocalHint: "Local terminal on this PC",
    newConnection: "New connection", import: "Import", export: "Export",
    importTitle: "Import connections",
    importFormatsHint: "Files: NephilTerm JSON, PuTTY (.reg), MobaXterm (.ini). Passwords are not imported.",
    importReplace: "Replace entire list",
    importAppend: "Append to existing",
    importDupHint: "If host, port and user match:",
    importDupAsk: "Ask when importing",
    importDupSkip: "Skip duplicates",
    importDupAdd: "Add as separate profiles",
    importDupOverwrite: "Overwrite existing",
    importDupTitle: "Duplicates found",
    importPickFile: "Choose file…",
    importDone: "Import",
    importPreview: "File: {fmt}, servers: {n}",
    importReplaceWarning: "Replace the entire server list?\nServers to remove: {old}. Servers to import: {new}.\nSaved passwords and key passphrases for existing connections will be deleted. Import does not restore passwords.",
    importInvalidJSON: "The file is not a valid NephilTerm export.",
    importPreviewChanged: "The file or server list has changed. Select the file again and review the data.",
    importDupPrompt: "Matches with saved servers: {n}. What to do?",
    togglePanel: "Toggle panel", panelLeft: "Panel left", panelRight: "Panel right", showServers: "Server list",
    panelServers: "Servers", panelSftp: "SFTP", addServer: "Add", addFolder: "Folder",
    welcomeTitle: "Saved servers", welcomeHint: "Double-click to connect. Right-click to edit.",
    searchPlaceholder: "Search…", settingsTitle: "Settings", stabGeneral: "General", stabTerminal: "Terminal", stabSession: "Session", stabKeys: "Keys",
    language: "Language", theme: "Theme", termTheme: "Terminal colors", themeDark: "Dark", themeLight: "Light", termClassic: "Classic",
    fontSize: "Font size", fontFamily: "Font", logDir: "Log folder", logEnable: "Record session logs",
    secAppearance:"Appearance", secConfirmations:"Confirmations", secColorScheme:"Scheme", secConnection:"Connection", secLogs:"Session log", secHotkeys:"Keyboard shortcuts", secServerStyle:"Server formatting", serverStyle:"Use server formatting", serverColors:"Colors", serverBold:"Bold text", serverQuestion:"Server question", serverQuestionAnswer:"Answer", serverQuestionHint:"The password is not automatically sent in response to this question.", useConnectionPassword:"Use connection password", answer:"Answer", interactiveCancelled:"Authentication cancelled", interactiveUnsupported:"The server requested an unsupported interactive authentication method.", interactiveTimeout:"The answer timed out.", secretReadFailure:"Cannot read the protected credential store.", logWarning:"Enable logging for new sessions?\n\nText logs may contain passwords or tokens from commands and the contents of configuration files or private keys displayed in the terminal. Logs are not encrypted. Hidden password input is not separately recorded. Keep logs in a private, protected folder.",
    logHint: "One file per session: servername_date.log, UTF-8. Default folder: logs next to NephilTerm.exe.",
    logTimingHint: "After saving, disabling stops recording in all open sessions. Enabling applies to new sessions.",
    keepAlive: "KeepAlive (sec; 0 = off)", keepAliveHint:"Common interval for new connections and reconnects.", stopClose:"close tab", stopReconnect:"restart session", stopSave:"save terminal text to a file", stopRestarting:"Reconnecting…", stopSaved:"Terminal text saved", stopSaveError:"Could not save terminal text", panelSide: "Panel",
    sideRight: "Right", sideLeft: "Left", save: "Save", cancel: "Cancel", close: "Close", yes: "Yes", browse: "Browse…",
    serverEditor: "Connection", connected: "Connected", disconnected: "Disconnected", error: "Error",
    refresh: "Refresh", upload: "Upload file", download: "Download", delete: "Delete", uploadFolder:"Upload folder", downloadFolder:"Download folder", folderScan:"Scanning contents…", folderTransfer:"Folder transfer", folderMerge:"The folder already exists. Merge folders and replace matching files? Other files are not deleted.", folderComplete:"Transfer complete", folderIncomplete:"Transfer incomplete. Files already transferred are retained.", folderFiles:"Files", folderDirs:"Folders", folderSkipped:"Skipped links and special files",
    srvName: "Name", srvHost: "Host", srvPort: "Port", srvUser: "User", srvFolder: "Group",
    srvAuth: "Auth", authPass: "Password", authKey: "Key file", srvPassword: "Password", srvKey: "Key path",
    passKeep: "Leave empty to keep",
    secMain: "Main", secSSH: "SSH", testConn: "Test",
    hkSearch: "Find server", hkNewConn: "New connection", hkReconnect: "Reconnect", hkCloseTab: "Close tab", hkNextTab: "Next tab", hkPrevTab: "Previous tab", hkCollision: "Shortcut already in use",
    ctxConnect: "Connect", ctxEdit: "Edit", ctxDelete: "Delete", ctxRename: "Rename", ctxChmod: "Permissions", ctxDownload: "Download",
    colName: "Name", colSize: "Size", colDate: "Modified", emptyServers: "No servers — click Add.",
    allFolders: "All", confirmDelete: "Delete?", confirmDeleteFile: "Delete file?", confirmDeleteFolder: "Delete folder?", confirmDeleteFiles: "Delete selected files?", confirmDeleteFolders: "Delete selected folders?", confirmDeleteMixed: "Delete selected files and folders?", ready: "Ready",
    folderPrompt: "Folder name", testOk: "Connection OK", testFail: "Failed", operationWorking:"Working…", operationComplete:"Operation complete",
    confirmCloseSessionSetting:"Confirm session closure", confirmExitSetting:"Confirm application exit", confirmPasteSetting:"Confirm terminal paste", confirmPasteHint:"Warn about newlines or pastes longer than 500 characters.", pasteWarning:"Paste text into the terminal?", pasteCount:"Characters", pasteNewline:"The text contains a newline and may execute commands on the server.", clipboardFailure:"Cannot access clipboard", confirmCloseSession:"Close session",closeSessionTitle:"Close session",closeSessionHint:"This session will be ended.",exitTitle:"Exit application",exitHint:"All open sessions will be ended.",
    termBackground:"Terminal background", termForeground:"Text color", schemeDefault:"From color scheme",
    colorBlack:"Black", colorWhite:"White", bgGraphite:"Graphite", bgNavy:"Dark blue", bgWarm:"Warm gray", fgGray:"Soft gray", fgGreen:"Muted green", fgAmber:"Amber",
  },
};

Object.assign(I18N.ru,{upload:"Загрузить файлы",uploadFolder:"Загрузить папки",download:"Скачать",transferSource:"Источник",transferDestination:"Назначение",transferOwner:"UID / GID",transferConflict:"Файл уже существует",transferReplace:"Заменить",transferSkip:"Пропустить",transferApplyAll:"Применить к оставшимся совпадениям",transferAwaiting:"Ожидается решение о замене",transferCancelled:"Передача отменена",transferUploading:"Загрузка",transferDownloading:"Скачивание",skippedConflicts:"Пропущено совпадений",bytesUnit:"байт"});
Object.assign(I18N.en,{upload:"Upload files",uploadFolder:"Upload folders",download:"Download",transferSource:"Source",transferDestination:"Destination",transferOwner:"UID / GID",transferConflict:"File already exists",transferReplace:"Replace",transferSkip:"Skip",transferApplyAll:"Apply to remaining conflicts",transferAwaiting:"Waiting for overwrite confirmation",transferCancelled:"Transfer cancelled",transferUploading:"Uploading",transferDownloading:"Downloading",skippedConflicts:"Conflicts skipped",bytesUnit:"bytes"});
Object.assign(I18N.ru,{authTitle:"Авторизация SSH",rememberSecret:"Сохранить в Windows",keyPassphrase:"Пароль ключа",keyPassphraseInvalid:"Неверный пароль ключа или повреждённый ключ.",keyRejected:"Сервер отклонил ключ. Проверьте пользователя и выбранный ключ.",connecting:"Подключение…",parentFolder:"Родительский каталог",folderRoot:"Без папки",authFailed:"Не удалось войти",selectServer:"Выберите сервер",noSsh:"Нет активной SSH-сессии",renameFolder:"Переименовать папку",deleteFolder:"Удалить папку",folderNotEmpty:"Папка не пуста",logHint:"Один читаемый текстовый файл на сессию. Настройки применяются к новым сессиям."});
Object.assign(I18N.en,{authTitle:"SSH authentication",rememberSecret:"Save in Windows",keyPassphrase:"Key passphrase",keyPassphraseInvalid:"Incorrect key passphrase or damaged key.",keyRejected:"The server rejected the selected key. Check the user and key.",connecting:"Connecting…",parentFolder:"Parent directory",folderRoot:"No folder",authFailed:"Authentication failed",selectServer:"Select a server",noSsh:"No active SSH session",renameFolder:"Rename folder",deleteFolder:"Delete folder",folderNotEmpty:"Folder is not empty",logHint:"One readable text file per session. Log settings apply to new sessions."});

Object.assign(I18N.ru,{startHint:"Выберите сервер в боковой панели. Двойной щелчок открывает сессию.",serverMore:"Импорт и экспорт",retry:"Повторить подключение",failure:"Не удалось подключиться",authNeeded:"Введите пароль для входа на сервер.",keyNeeded:"Введите пароль закрытого ключа.",authRejected:"Сервер отклонил данные для входа. Проверьте пользователя и пароль или ключ.",netFailure:"Не удалось связаться с сервером. Проверьте адрес, порт и доступность сети.",hostChanged:"Ключ сервера изменился. Подключение остановлено для вашей безопасности.",hostNotTrusted:"Ключ сервера не подтверждён.",keyFailure:"Не удалось прочитать закрытый ключ. Проверьте файл и его формат.",shellFailure:"Вход выполнен, но сервер не открыл терминал.",logFailure:"Не удалось открыть файл журнала сессии. Проверьте папку логов в настройках.",secretFailure:"Не удалось сохранить данные входа в Windows.",profileFailure:"Проверьте параметры подключения.",unknownFailure:"Подключение не открыто. Подробности ниже.",terminalFailure:"Вход выполнен, но не удалось показать вкладку терминала.",connectedWarning:"Терминал подключён. ",logWriteFailure:"Не удалось записать журнал сессии. Проверьте папку логов.",stageNetwork:"Подключение к серверу…",stageHost:"Проверка ключа сервера…",stageQuestion:"Ожидается ответ на вопрос сервера…",stageShell:"Открытие терминала…",stageLog:"Подготовка журнала…",stageTerminal:"Запуск вкладки терминала…",startupFailure:"Не удалось открыть данные программы",panelExpand:"Показать панель",panelCollapse:"Свернуть панель",localFailure:"Не удалось открыть локальный терминал",sessionEnded:"Сессия завершена",noServersFound:"Серверы не найдены",folderDuplicate:"Папка с таким именем уже существует",authRequired:"Требуется пароль",connWarning:"Предупреждение сессии",reconnectFailed:"Переподключение не удалось",saveFailed:"Не удалось сохранить подключение",checking:"Проверяю подключение…",overwriteFile:"Файл уже существует. Заменить?"});
Object.assign(I18N.en,{startHint:"Select a server in the side panel. Double-click to open a session.",serverMore:"Import and export",retry:"Retry connection",failure:"Connection failed",authNeeded:"Enter the server password.",keyNeeded:"Enter the private key passphrase.",authRejected:"The server rejected the credentials. Check the user and password or key.",netFailure:"Cannot reach the server. Check the address, port and network.",hostChanged:"The server key changed. Connection stopped for your security.",hostNotTrusted:"The server key was not trusted.",keyFailure:"Cannot read the private key. Check its file and format.",shellFailure:"Authentication succeeded, but the server did not open a terminal.",logFailure:"Cannot open the session log. Check the log folder in Settings.",secretFailure:"Cannot save the credentials in Windows.",profileFailure:"Check the connection settings.",unknownFailure:"The connection did not open. See details below.",terminalFailure:"Authentication succeeded, but the terminal tab could not be displayed.",connectedWarning:"The terminal is connected. ",logWriteFailure:"Could not write the session log. Check the log folder.",stageNetwork:"Connecting to the server…",stageHost:"Verifying the server key…",stageQuestion:"Waiting for an answer to the server question…",stageShell:"Opening the terminal…",stageLog:"Preparing session log…",stageTerminal:"Opening the terminal tab…",startupFailure:"Cannot open application data",panelExpand:"Show panel",panelCollapse:"Hide panel",localFailure:"Cannot open the local terminal",sessionEnded:"Session ended",noServersFound:"No matching servers",folderDuplicate:"A folder with this name already exists",authRequired:"Password required",connWarning:"Session warning",reconnectFailed:"Reconnect failed",saveFailed:"Cannot save the connection",checking:"Testing connection…",overwriteFile:"The file already exists. Replace it?"});

Object.assign(I18N.ru,{sftpFollow:"Следовать за терминалом",sftpFollowUnavailable:"Каталог терминала недоступен"});
Object.assign(I18N.en,{sftpFollow:"Follow terminal",sftpFollowUnavailable:"Terminal directory unavailable"});

const DEFAULT_TERMINAL_FONT = "DejaVu Sans Mono";
const PASTE_CONFIRM_LIMIT = 500;
const MONO_FONTS = [
  DEFAULT_TERMINAL_FONT, "Cascadia Mono", "Cascadia Code", "Consolas", "Lucida Console", "Courier New",
  "JetBrains Mono", "Fira Code", "Source Code Pro", "IBM Plex Mono", "Ubuntu Mono",
];
let availableTerminalFonts = [DEFAULT_TERMINAL_FONT];

const TERM_THEMES = {
  dark: {background:"#000000",foreground:"#ececec",cursor:"#b4b4c0",cursorAccent:"#000000",selectionBackground:"#4b505b",black:"#000000",brightBlack:"#363636",red:"#ff6060",brightRed:"#ff8080",green:"#60ff60",brightGreen:"#80ff80",yellow:"#ffff36",brightYellow:"#ffff80",blue:"#6060ff",brightBlue:"#8080ff",magenta:"#ff36ff",brightMagenta:"#ff80ff",cyan:"#36ffff",brightCyan:"#80ffff",white:"#ececec",brightWhite:"#ffffff"},
  light: { background: "#fafafa", foreground: "#1c2430", cursor: "#1c2430" },
  classic: { background: "#000000", foreground: "#c0c0c0", cursor: "#c0c0c0" },
};

const TERM_BACKGROUNDS = {black:"#000000",white:"#ffffff",graphite:"#262b30",navy:"#202d3b",warm:"#37332f"};
const TERM_FOREGROUNDS = {black:"#000000",white:"#ffffff",softGray:"#bfc5ca",mutedGreen:"#a4bd9b",amber:"#d6b17c"};
const TERM_FOREGROUNDS_LIGHT = {black:"#000000",white:"#ffffff",softGray:"#56616b",mutedGreen:"#48634b",amber:"#825b22"};

const state = {
  settings: {},
  folders: [],
  profiles: [],
  sessions: new Map(),
  activeSession: null,
  activeSftpSession: null,
  activePanel: "servers", selectedProfile: "", selectedFolder: "", collapsedFolders: new Set(),
  pending: new Map(), pendingClosed: new Map(), pendingWarnings: new Map(), retired: new Set(), connecting: new Set(),
  sftpFollow:false, sftpFollowGeneration:0, sftpFollowTimer:null,
  sftpEpoch: 0, sftpStates: new Map(), sftpPicking:false, folderTransfer:null, attempts: new Map(), activeAttempt: null, initialized: false,

  editingProfile: null,
  promptCb: null,
  confirmCb: null, confirmCancelCb: null, sshQuestionQueue: [], activeSSHQuestion:null, reconnectAuthId:null,
  closeSessionId: null, exitRequest: 0,
  previewTerm: null,
  defaultLogDir: "",
  importJob: null,
};

function t(k) {
  return (I18N[state.settings.language] || I18N.ru)[k] || k;
}

function applyI18n() {
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    el.textContent = t(el.getAttribute("data-i18n"));
  });
  document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
    el.placeholder = t(el.getAttribute("data-i18n-placeholder"));
  });
  const maps = [
    ["setTheme", ["themeDark", "themeLight"]],
    ["setTermTheme", ["themeDark", "themeLight", "termClassic"]],
    ["setPanelSide", ["sideRight", "sideLeft"]],
  ];
  for (const [id, keys] of maps) {
    const sel = document.getElementById(id);
    if (!sel) continue;
    keys.forEach((k, i) => { if (sel.options[i]) sel.options[i].text = t(k); });
  }
  document.querySelectorAll("[data-i18n-opt]").forEach((el) => {
    el.textContent = t(el.getAttribute("data-i18n-opt"));
  });
  const auth = document.getElementById("srvAuth");
  if (auth) {
    const current=auth.value || "password";
    auth.innerHTML = `<option value="password">${t("authPass")}</option><option value="key">${t("authKey")}</option>`;
    auth.value=current;
  }
  document.querySelectorAll("[data-title]").forEach(el => {el.title=t(el.dataset.title);el.setAttribute("aria-label",el.title);});
  updatePanelLabels();
  renderSftpFollowControl();
}

function setStatusKind(kind) {
  const dot = document.getElementById("statusDot");
  if (!dot) return;
  dot.classList.remove("ok", "busy", "err");
  if (kind) dot.classList.add(kind);
}

const operationStatusDuration=5000;
let statusTimer=null,statusRevision=0;
const statusOperations=new Map();
function setStatus(msg, conn = "", kind = "") {
  clearTimeout(statusTimer);statusTimer=null;statusRevision++;
  document.getElementById("statusText").textContent = msg;
  document.getElementById("statusConn").textContent = conn;
  document.getElementById("statusbar").title = [msg,conn].filter(Boolean).join(" — ");
  if (kind) setStatusKind(kind);
  else if (msg === t("ready")) setStatusKind("");
  else if (msg === t("error") || msg === t("testFail") || String(conn).length > 80) setStatusKind("err");
  else if (msg.includes("…")) setStatusKind("busy");
  else if (msg === t("connected") || msg === t("testOk")) setStatusKind("ok");
  else setStatusKind("");
}
function sessionStatusDetail(session){
  const profile=state.profiles.find(p=>p.id===session.profileID);
  return `${session.title}${profile?" — "+profile.username+"@"+profile.host:""}`;
}
function restoreCurrentStatus(){
  if(!state.initialized)return;
  const attempt=state.attempts.get(state.activeAttempt),session=state.sessions.get(state.activeSession);
  if(attempt){
    const auth=attempt.phase==="auth",busy=attempt.phase==="busy";
    setStatus(busy?t("connecting"):auth?t("authTitle"):t("failure"),attempt.profile.name,busy||auth?"busy":"err");return;
  }
  if(session?.restarting){setStatus(t("stopRestarting"),session.title,"busy");return;}
  const pending=[...statusOperations.values()].at(-1);
  if(pending){setStatus(t(pending.key),pending.conn,"busy");return;}
  if(session){setStatus(session.connected?t("connected"):t("disconnected"),session.connected?sessionStatusDetail(session):session.error||session.title,session.connected?"ok":"err");return;}
  setStatus(t("ready"));
}
// Operation results are temporary. durable session updates and subsequent
// operations invalidate an earlier timeout instead of restoring stale text.
function showOperationStatus(msg,conn="",kind=""){
  if(statusOperations.size){restoreCurrentStatus();return;}
  setStatus(msg,conn,kind);
  if(!state.initialized)return;
  const revision=statusRevision;
  statusTimer=setTimeout(()=>{if(revision===statusRevision)restoreCurrentStatus();},operationStatusDuration);
}
function beginStatusOperation(key,conn=""){
  const token=Symbol();statusOperations.set(token,{key,conn});setStatus(t(key),conn,"busy");return token;
}
function endStatusOperation(token,result=null){
  if(!statusOperations.delete(token))return;
  if(result&&!statusOperations.size)showOperationStatus(...result);else restoreCurrentStatus();
}
async function withSftpOperationStatus(title,action){
  const token=beginStatusOperation("operationWorking",title);
  try{const result=await action();endStatusOperation(token,[t("operationComplete"),title,"ok"]);return result;}
  finally{endStatusOperation(token);}
}

function errorText(e){
  const detail=typeof e==="string"?e:e?.message||String(e);
  const ru=state.settings.language==="ru";
  return detail
    .replace("PRESERVE_PERMISSIONS:",ru?"Не удалось сохранить права, владельца или группу. Исходный файл не заменён:":"Could not preserve permissions or ownership. Original file was not replaced:")
    .replace("TRANSFER_CHANGED:",ru?"Файлы изменились после проверки. Начните передачу заново:":"Files changed after preview. Start the transfer again:")
    .replace("DESTINATION_CHANGED:",ru?"Файл на сервере изменился во время передачи. Замена отменена:":"The remote file changed during transfer. Replacement cancelled:")
    .replace("SFTP_DIRECTORY_NOT_EMPTY:",ru?"Папка не пуста. Сначала удалите её содержимое:":"The folder is not empty. Delete its contents first:");
}
function showError(title,e,message=""){
  const detail=errorText(e);showOperationStatus(title,detail,"err");
  document.getElementById("errorTitle").textContent=title;
  document.getElementById("errorMessage").textContent=message;
  document.getElementById("errorDetails").textContent=detail;
  const dlg=document.getElementById("dlgError");if(!dlg.open)dlg.showModal();
}
function showSessionWarning(session,warning){
  const reasons=[];if(warning.includes("SESSION_LOG:"))reasons.push(t("logFailure"));if(warning.includes("SAVE_SECRET:"))reasons.push(t("secretFailure"));if(warning.startsWith("log: "))reasons.push(t("logWriteFailure"));
  session.error=warning;showError(t("connWarning"),warning,session.title+" — "+(session.connected?t("connectedWarning"):"")+reasons.join(" "));
}
function classifyConnectionError(e){
  const msg=errorText(e);let key="unknownFailure", phase="error";
  if(msg.includes("AUTH_REQUIRED")){key="authRequired";phase="auth";}
  else if(msg.includes("KEY_PASSPHRASE_INVALID")){key="keyPassphraseInvalid";phase="auth";}
  else if(msg.includes("KEY_REJECTED"))key="keyRejected";
  else if(/AUTH_FAILED|unable to authenticate|incorrect password|incorrect passphrase/i.test(msg)){key="authRejected";phase="auth";}
  else if(msg.includes("HOST_KEY_CHANGED"))key="hostChanged";
  else if(msg.includes("HOST_KEY_NOT_TRUSTED"))key="hostNotTrusted";
  else if(msg.includes("PRIVATE_KEY:"))key="keyFailure";
  else if(msg.includes("SHELL:"))key="shellFailure";
  else if(msg.includes("TERMINAL_UI:"))key="terminalFailure";
  else if(msg.includes("SESSION_LOG:"))key="logFailure";
  else if(msg.includes("SAVE_SECRET:"))key="secretFailure";
  else if(msg.includes("SECRET_READ:"))key="secretReadFailure";
  else if(msg.includes("INTERACTIVE_CANCELLED"))key="interactiveCancelled";
  else if(msg.includes("INTERACTIVE_TIMEOUT"))key="interactiveTimeout";
  else if(msg.includes("INTERACTIVE_UNSUPPORTED"))key="interactiveUnsupported";
  else if(/NETWORK:|HANDSHAKE_TIMEOUT:|connection refused|no such host|timed out|i\/o timeout|network is unreachable/i.test(msg))key="netFailure";
  else if(msg.includes("PROFILE_INCOMPLETE")||msg.includes("PROFILE_INVALID")||msg.includes("PROFILE_CHANGED"))key="profileFailure";
  return {phase,key,detail:msg};
}
function updateChrome(){
  const attempt=state.activeAttempt && state.attempts.get(state.activeAttempt);
  const session=state.activeSession && state.sessions.get(state.activeSession);
  const home=!attempt&&!session;
  state.forceHome=!session;
  document.getElementById("homeScreen").classList.toggle("hidden",!home);
  document.getElementById("connectionPane").classList.toggle("hidden",!attempt);
  document.getElementById("sessionArea").classList.toggle("hidden",!session);
  document.getElementById("tabbar").classList.toggle("hidden",state.sessions.size+state.attempts.size===0);
  for(const tab of document.querySelectorAll(".tab")){
    const active=(!!session&&tab.dataset.sessionId===state.activeSession)||(!!attempt&&tab.dataset.attemptId===state.activeAttempt);
    tab.classList.toggle("active",active);tab.setAttribute("aria-selected",String(active));
  }
  document.querySelectorAll('[data-action="reconnect"]').forEach(b=>b.disabled=!session||session.type!=="ssh"||state.connecting.has(session.profileID));
  document.querySelectorAll('[data-action="close-tab"]').forEach(b=>b.disabled=home);
}

function b64ToBytes(b64) {
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

// Xterm measures character cells when it opens. The first terminal must not
// measure an unloaded web font, otherwise the wider fallback metrics persist.
async function preloadTerminalFonts(){
  await Promise.all([
    document.fonts.load('400 14px "Nephil DejaVu Mono"',"Wф"),
    document.fonts.load('700 14px "Nephil DejaVu Mono"',"Wф")
  ]);
  await document.fonts.ready;
}
function terminalFontStack(name) {
  return name===DEFAULT_TERMINAL_FONT ? '"Nephil DejaVu Mono", monospace' : `"${name.replaceAll('"','')}", "Nephil DejaVu Mono", monospace`;
}
function refreshAvailableTerminalFonts(current) {
  const candidates = MONO_FONTS.includes(current) || !current ? MONO_FONTS : [...MONO_FONTS, current];
  availableTerminalFonts = [DEFAULT_TERMINAL_FONT];
  try {
    const canvas = document.createElement("canvas");
    canvas.width = 800; canvas.height = 75;
    const ctx = canvas.getContext("2d", {willReadFrequently:true});
    if (!ctx) return;
    // The font API reports missing system fonts as loaded. Compare the actual
    // rendered glyphs, not just character widths (monospace fonts can match).
    const glyphs = "W@#&il1O0 0123456789 ЖфБю ┌─┐";
    const pixels = name => {
      ctx.clearRect(0,0,canvas.width,canvas.height);
      ctx.font = `400 24px ${terminalFontStack(name)}`;
      ctx.fillText(glyphs,2,27);
      ctx.font = `700 24px ${terminalFontStack(name)}`;
      ctx.fillText(glyphs,2,59);
      return ctx.getImageData(0,0,canvas.width,canvas.height).data;
    };
    const fallback = pixels(DEFAULT_TERMINAL_FONT);
    for (const name of candidates) {
      if (name===DEFAULT_TERMINAL_FONT) continue;
      if (pixels(name).some((value,index)=>value!==fallback[index])) availableTerminalFonts.push(name);
    }
  } catch {
    // Without a reliable rendering check, only the bundled font is guaranteed.
    availableTerminalFonts = [DEFAULT_TERMINAL_FONT];
  }
}
function termOpts(settings=state.settings) {
  const chosen=availableTerminalFonts.includes(settings.fontFamily)?settings.fontFamily:DEFAULT_TERMINAL_FONT;
  const family=terminalFontStack(chosen);
  const theme={...(TERM_THEMES[settings.termTheme]||TERM_THEMES.dark)};
  const background=TERM_BACKGROUNDS[settings.termBackground];
  const lightBackground=background==="#ffffff"||(!background&&settings.termTheme==="light");
  const foreground=(lightBackground?TERM_FOREGROUNDS_LIGHT:TERM_FOREGROUNDS)[settings.termForeground];
  if(background){
    theme.background=background;
    // With a custom background and no explicit text color, keep the default text readable.
    if(!foreground){
      if(lightBackground&&settings.termTheme!=="light"){theme.foreground=TERM_FOREGROUNDS.black;theme.cursor=theme.foreground;}
      else if(!lightBackground&&settings.termTheme==="light"){theme.foreground=TERM_FOREGROUNDS.softGray;theme.cursor=theme.foreground;}
    }
    theme.cursorAccent=background;
  }
  if(foreground){theme.foreground=foreground;theme.cursor=foreground;theme.cursorAccent=theme.background;}
  return {fontFamily:family,fontSize:settings.fontSize||14,theme,fontWeightBold:settings.serverStyle!==false&&settings.serverBold!==false?"bold":"normal",convertEol:false,cursorStyle:"block",cursorBlink:false,scrollback:10000};
}

// Keep the raw terminal stream intact. The bundled xterm DOM renderer retains
// formatting for scrollback, so toggling server colors is reversible immediately.
function applyServerStyle(host,settings=state.settings){
  host.classList.toggle("terminal-monochrome",settings.serverStyle===false||settings.serverColors===false);
}
function syncStyleControls(){
  const enabled=document.getElementById("setServerStyle").checked;
  document.getElementById("setServerColors").disabled=!enabled;
  document.getElementById("setServerBold").disabled=!enabled;
  document.getElementById("serverStyleChildren").classList.toggle("inactive",!enabled);
}
function populateFontSelect(current) {
  const sel = document.getElementById("setFontFamily");
  if (!sel) return;
  sel.innerHTML = "";
  refreshAvailableTerminalFonts(current);
  const cur = availableTerminalFonts.includes(current) ? current : DEFAULT_TERMINAL_FONT;
  for (const f of availableTerminalFonts) {
    const o = document.createElement("option");
    o.value = f;
    o.textContent = f === DEFAULT_TERMINAL_FONT ? f+(state.settings.language==="en"?" (built-in)":" (встроенный)") : f;
    sel.appendChild(o);
  }
  sel.value = cur;
}

function disposePreview(){
 const term=state.previewTerm;state.previewTerm=null;
 if(term){setTimeout(()=>term.dispose(),100);}
}
function refreshPreview() {
  const box=document.getElementById("termPreview");
  if(!box||!box.offsetWidth)return;
  const settings={...state.settings,fontFamily:document.getElementById("setFontFamily").value,fontSize:Number(document.getElementById("setFontSize").value),termTheme:document.getElementById("setTermTheme").value,termBackground:document.getElementById("setTermBackground").value,termForeground:document.getElementById("setTermForeground").value,serverStyle:document.getElementById("setServerStyle").checked,serverColors:document.getElementById("setServerColors").checked,serverBold:document.getElementById("setServerBold").checked};
  if(settings.fontSize<10||settings.fontSize>28)return;
  let term=state.previewTerm;
  if(!term){
    box.innerHTML="";
    term=new Terminal({...termOpts(settings),disableStdin:true});state.previewTerm=term;
    const fit=new FitAddon.FitAddon();term.loadAddon(fit);term.open(box);state.previewFit=fit;
    term.write("\x1b[32muser@server\x1b[0m:~$ ls -l\r\n\x1b[1;34mfolder/\x1b[0m  \x1b[1;32mscript.sh\x1b[0m  README.md\r\n");
  }else Object.assign(term.options,termOpts(settings));
  applyServerStyle(box,settings);
  state.previewFit.fit();
  document.fonts.ready.then(()=>{if(state.previewTerm===term){term.refresh(0,term.rows-1);state.previewFit.fit();}});
}

function closeMenus() {
  document.querySelectorAll(".menu-item").forEach((m) => m.classList.remove("open"));
}

function terminalFailure(id,error){
  markDisconnected(id,errorText(error));
}
function queueResize(id,cols,rows){
  const s=state.sessions.get(id);if(!s?.connected||cols<2||rows<1)return;
  s.size=[cols,rows];if(s.resizing)return;s.resizing=true;
  (async()=>{try{while(s.connected&&state.sessions.get(id)===s&&s.size){const size=s.size;s.size=null;await ResizeTerminal(id,...size);}}catch(e){if(s.connected&&state.sessions.has(id))terminalFailure(id,e);}finally{s.resizing=false;}})();
}
// Serialise clipboard copies so the final selection wins. Reading is done only
// on an explicit paste gesture. All paste paths use the same confirmation gate.
let clipboardWrite=null;
function copyTerminalSelection(term){
  if(!term.hasSelection())return;
  const text=term.getSelection();if(!text)return;
  const previous=clipboardWrite;
  const pending=(previous?previous.catch(()=>{}):Promise.resolve()).then(async()=>{
    const result=await window.runtime.ClipboardSetText(text);
    if(result===false)throw Error(t("clipboardFailure"));
  });
  clipboardWrite=pending;
  pending.catch(e=>showOperationStatus(t("clipboardFailure"),errorText(e),"err")).finally(()=>{if(clipboardWrite===pending)clipboardWrite=null;});
}
function pasteTarget(id){
  const sess=state.sessions.get(id);
  return sess?.connected&&state.activeSession===id&&!sess.restarting?sess:null;
}
function confirmTerminalPaste(id,text){
  const sess=pasteTarget(id);if(!sess||typeof text!=="string"||!text||document.querySelector("dialog[open]"))return;
  const paste=()=>{if(pasteTarget(id)===sess){sess.term.focus();sess.term.paste(text);}};
  const hasNewline=/[\r\n]/.test(text);
  let length=0;for(const ch of text)length++;
  if(state.settings.confirmPaste!==false&&(hasNewline||length>PASTE_CONFIRM_LIMIT)){
    confirmDlg(t("pasteWarning")+"\n"+t("pasteCount")+": "+length+(hasNewline?"\n"+t("pasteNewline"):""),paste);
    document.querySelector('#dlgConfirm [data-action="confirm-no"]').focus();
  }else paste();
}
async function pasteFromClipboard(id){
  const sess=pasteTarget(id);if(!sess||document.querySelector("dialog[open]"))return;
  try{
    if(clipboardWrite)await clipboardWrite;
    const text=await ReadClipboardText();
    if(pasteTarget(id)===sess)confirmTerminalPaste(id,text);
  }catch(e){showError(t("clipboardFailure"),e);}
}
function bindTerminalClipboard(term,screen,id){
  term.onSelectionChange(()=>{if(state.sessions.has(id)&&term.hasSelection())copyTerminalSelection(term);});
  screen.addEventListener("contextmenu",e=>{
    e.preventDefault();e.stopImmediatePropagation();
    if(e.button===2)void pasteFromClipboard(id);
  },true);
  // Capture before the xterm paste listener (which would send bytes immediately).
  screen.addEventListener("paste",e=>{
    e.preventDefault();e.stopImmediatePropagation();
    if(!pasteTarget(id))return;
    if(e.clipboardData)confirmTerminalPaste(id,e.clipboardData.getData("text/plain"));
    else void pasteFromClipboard(id);
  },true);
}
function createTerm(sessionId,kind){
  const host=document.createElement("div");host.className="term-pane";host.dataset.sessionId=sessionId;applyServerStyle(host);
  const screen=document.createElement("div");screen.className="terminal-screen";
  const stop=document.createElement("section");stop.className="session-stop hidden";stop.tabIndex=0;
  stop.innerHTML='<div class="stop-title"></div><div class="stop-actions"></div>';
  for(const [key,label,action] of [["Enter","stopClose",()=>requestCloseSession(sessionId)],["R","stopReconnect",()=>restartSession(sessionId)],["S","stopSave",()=>saveStoppedTerminal(sessionId)]]){
    const button=document.createElement("button");button.type="button";button.className="stop-action";button.dataset.stopKey=key;
    const kbd=document.createElement("kbd");kbd.textContent=key;
    const text=document.createElement("span");text.dataset.i18n=label;text.textContent=t(label);
    button.append(kbd,document.createTextNode(" — "),text);button.addEventListener("click",action);
    stop.querySelector(".stop-actions").appendChild(button);
  }
  host.append(screen,stop);
  document.getElementById("terminals").appendChild(host);
  let term,ro;
  try{
    term=new Terminal(termOpts());const fit=new FitAddon.FitAddon();term.loadAddon(fit);term.open(screen);
    ro=new ResizeObserver(()=>{if(screen.offsetWidth&&screen.offsetHeight)fit.fit();});ro.observe(screen);
    term.onResize(({cols,rows})=>queueResize(sessionId,cols,rows));
    // Native Wails dispatches bindings concurrently. A per-session FIFO preserves typed bytes.
    term.onData(d=>{const s=state.sessions.get(sessionId);if(!s?.connected)return;
      // A command may change the cwd before the shell reports another OSC 7.
      s.oscCwd=null;
      s.input=s.input.then(()=>{if(s.connected&&state.sessions.get(sessionId)===s)return WriteTerminal(sessionId,d);}).catch(e=>terminalFailure(sessionId,e));
    });
    bindTerminalClipboard(term,screen,sessionId);
    if(kind==="ssh")term.parser.registerOscHandler(7,data=>{
      const session=state.sessions.get(sessionId);
      if(session){
        const path=reportedWorkingDir(session,data);
        // Keep a unique, unconsumed report rather than a reusable cached path.
        session.oscCwd=state.sftpFollow&&path?{path}:null;
        if(session.oscCwd)requestSftpFollow(sessionId);
      }
      return true;
    });
    term.attachCustomKeyEventHandler(e=>{
      if(e.type==="keydown"&&e.ctrlKey&&!e.altKey&&!e.metaKey){
        // Use the physical V key in both keyboard layouts. Keep clipboard
        // confirmation identical to paste events and right-click.
        if(e.key.toLowerCase()==="v"||e.code==="KeyV"){e.preventDefault();if(!e.repeat)void pasteFromClipboard(sessionId);return false;}
        if(e.shiftKey&&(e.key.toLowerCase()==="c"||e.code==="KeyC")){e.preventDefault();copyTerminalSelection(term);return false;}
      }
      return true;
    });
    return {term,fit,host,screen,stop,ro,connected:true,type:kind,error:"",input:Promise.resolve(),resizing:false,size:null,restarting:false,saving:false};
  }catch(e){ro?.disconnect();term?.dispose();host.remove();throw e;}
}
function clearAttemptInput(){document.getElementById("authSecret").value="";document.getElementById("authRemember").checked=false;}
function activateSession(id){
  const s=state.sessions.get(id);if(!s)return;
  clearAttemptInput();state.activeAttempt=null;state.activeSession=id;state.forceHome=false;
  document.querySelectorAll(".term-pane").forEach(p=>p.classList.toggle("active",p.dataset.sessionId===id));
  setStatus(s.connected?t("connected"):t("disconnected"),s.connected?sessionStatusDetail(s):s.error||s.title,s.connected?"ok":"err");
  updateChrome();switchSftpSession(s.type==="ssh"&&s.connected?id:null);
  requestAnimationFrame(()=>{if(state.activeSession===id){s.fit.fit();if(s.connected){s.term.focus();queueResize(id,s.term.cols,s.term.rows);}else s.stop.focus({preventScroll:true});}});
  document.fonts.ready.then(()=>{if(state.activeSession===id&&state.sessions.get(id)===s){s.term.refresh(0,s.term.rows-1);s.fit.fit();}});
}
function activateRelativeTab(direction){
  const tabs=[...document.querySelectorAll("#tabbar .tab")];
  if(!tabs.length)return;
  const index=tabs.findIndex(tab=>tab.classList.contains("active"));
  const next=tabs[index<0?(direction>0?0:tabs.length-1):(index+direction+tabs.length)%tabs.length];
  if(next.classList.contains("active"))return;
  if(next.dataset.sessionId)activateSession(next.dataset.sessionId);
  else if(next.dataset.attemptId)activateAttempt(next.dataset.attemptId);
  next.scrollIntoView({block:"nearest",inline:"nearest"});
}
function activateLastTab(){
  const tab=[...document.querySelectorAll("#tabbar .tab")].pop();
  if(tab?.dataset.sessionId)activateSession(tab.dataset.sessionId);
  else if(tab?.dataset.attemptId)activateAttempt(tab.dataset.attemptId);
  else showHome();
}
function requestCloseSession(id){
  const s=state.sessions.get(id);if(!s)return;
  if(s.connected&&state.settings.confirmCloseSession!==false){
    const dialog=document.getElementById("dlgCloseSession");
    if(dialog.open)return;
    state.closeSessionId=id;
    document.getElementById("closeSessionTarget").textContent=s.title;
    dialog.showModal();
    dialog.querySelector('[data-action="session-close-cancel"]').focus();
  }else closeSessionUi(id);
}
function respondSessionClose(approved){
  const id=state.closeSessionId;
  state.closeSessionId=null;
  document.getElementById("dlgCloseSession").close();
  if(approved&&id)closeSessionUi(id);
}
async function showExitDialog(id){
  if(!state.initialized||state.exitRequest)return;
  if(!await ExitDialogShown(id)||state.exitRequest)return;
  state.exitRequest=id;
  const dialog=document.getElementById("dlgExit");
  try{
    dialog.showModal();
    dialog.querySelector('[data-action="exit-cancel"]').focus();
  }catch(err){
    if(dialog.open)dialog.close();
    state.exitRequest=0;
    await RespondExitDialog(id,false);
    throw err;
  }
}
async function respondExitDialog(approved){
  const id=state.exitRequest;
  if(!id)return;
  const dialog=document.getElementById("dlgExit");
  // Keep the request reserved until the native side resolves it.
  if(!dialog.open)return;
  dialog.close();
  try{await RespondExitDialog(id,approved);}
  finally{state.exitRequest=0;}
}
function closeSessionUi(id,closeBackend=true){
  const s=state.sessions.get(id);if(!s)return;
  const active=state.activeSession===id;
  state.retired.add(id);state.pending.delete(id);state.pendingClosed.delete(id);state.pendingWarnings.delete(id);s.connected=false;
  if(closeBackend)CloseSession(id).catch(e=>showError(t("error"),e));
  s.ro.disconnect();s.host.remove();s.term.dispose();state.sessions.delete(id);state.sftpStates.delete(id);
  document.querySelector(`.tab[data-session-id="${CSS.escape(id)}"]`)?.remove();
  if(active){state.activeSession=null;activateLastTab();}else updateChrome();
}
function buildTab(title,kind,onOpen,onClose){
  const tab=document.createElement("div");tab.className="tab";tab.tabIndex=0;tab.setAttribute("role","tab");
  const icon=kind==="ssh"?"terminal":kind==="cmd"?"cmd":"powershell";
  tab.innerHTML=`<i class="glyph ${icon}"></i><span class="tab-indicator"></span><span class="title"></span><button type="button" class="close">×</button>`;
  tab.querySelector(".title").textContent=title;tab.title=title;
  const close=tab.querySelector(".close");close.title=t("hkCloseTab");close.setAttribute("aria-label",close.title);
  close.addEventListener("click",e=>{e.stopPropagation();onClose();});
  tab.draggable=true;
  tab.addEventListener("mousedown",e=>{tab.draggable=!e.target.closest(".close");});
  tab.addEventListener("click",onOpen);tab.addEventListener("keydown",e=>{if(e.target===tab&&["Enter"," "].includes(e.key)){e.preventDefault();onOpen();}});
  return tab;
}
// Move only the tab node. Terminal panes, SSH handles and session IDs stay intact.
function bindTabReordering(){
  const bar=document.getElementById("tabbar");
  let source=null, target=null, after=false;
  const clearMarker=()=>{target?.classList.remove("drop-before","drop-after");target=null;};
  const clear=()=>{clearMarker();source?.classList.remove("tab-dragging");source=null;};
  bar.addEventListener("dragstart",e=>{
    const tab=e.target.closest(".tab");
    if(!tab||!tab.draggable||e.target.closest(".close")||!e.dataTransfer){e.preventDefault();return;}
    clear();source=tab;source.classList.add("tab-dragging");
    e.dataTransfer.effectAllowed="move";
    e.dataTransfer.setData("text/plain","NephilTerm tab");
  });
  const locate=e=>{
    clearMarker();
    if(!source?.isConnected||source.parentElement!==bar)return;
    const tabs=[...bar.querySelectorAll(".tab")],tab=e.target.closest(".tab");
    if(tab===source)return;
    if(tab&&tabs.includes(tab)){
      const rect=tab.getBoundingClientRect();
      target=tab;after=e.clientX>=rect.left+rect.width/2;
    }else if(tabs.length){
      const other=tabs.filter(t=>t!==source);
      if(!other.length)return;
      target=other.find(t=>e.clientX<t.getBoundingClientRect().left)||other.at(-1);
      after=e.clientX>=target.getBoundingClientRect().left+target.getBoundingClientRect().width/2;
    }
    target?.classList.add(after?"drop-after":"drop-before");
  };
  bar.addEventListener("dragover",e=>{
    if(!source?.isConnected)return;
    e.preventDefault();e.dataTransfer.dropEffect="move";
    const rect=bar.getBoundingClientRect();
    if(e.clientX<rect.left+24)bar.scrollLeft-=18;
    else if(e.clientX>rect.right-24)bar.scrollLeft+=18;
    locate(e);
  });
  bar.addEventListener("dragleave",e=>{if(!bar.contains(e.relatedTarget))clearMarker();});
  bar.addEventListener("drop",e=>{
    if(!source?.isConnected)return;
    e.preventDefault();locate(e);
    if(target?.isConnected&&target!==source)bar.insertBefore(source,after?target.nextSibling:target);
    clear();updateChrome();
  });
  bar.addEventListener("dragend",clear);
}
function registerSession(id,title,kind,profileID,activate=true,replaceTab=null){
  let bundle,tab;const previousSession=state.activeSession,previousAttempt=state.activeAttempt;
  try{
    bundle=createTerm(id,kind);const session={...bundle,title,profileID,profileHost:state.profiles.find(p=>p.id===profileID)?.host};state.sessions.set(id,session);
    for(const bytes of state.pending.get(id)||[])session.term.write(bytes);state.pending.delete(id);
    tab=buildTab(title,kind,()=>activateSession(id),()=>requestCloseSession(id));tab.dataset.sessionId=id;
    if(replaceTab?.isConnected)replaceTab.replaceWith(tab);else document.getElementById("tabbar").appendChild(tab);
    if(state.pendingClosed.has(id)){markDisconnected(id,state.pendingClosed.get(id));state.pendingClosed.delete(id);}
    if(activate)activateSession(id);else updateChrome();
    const warning=state.pendingWarnings.get(id);if(warning){state.pendingWarnings.delete(id);showSessionWarning(session,warning);}
    return session;
  }catch(e){
    state.retired.add(id);state.pending.delete(id);state.pendingClosed.delete(id);state.sessions.delete(id);state.sftpStates.delete(id);
    if(tab?.isConnected&&replaceTab)tab.replaceWith(replaceTab);else tab?.remove();bundle?.ro.disconnect();bundle?.host.remove();bundle?.term.dispose();CloseSession(id).catch(()=>{});state.pendingWarnings.delete(id);
    state.activeSession=previousSession;state.activeAttempt=previousAttempt;updateChrome();
    throw Error("TERMINAL_UI: "+errorText(e));
  }
}
function renderStoppedSession(sess){
  const options=termOpts();
  sess.stop.style.setProperty("--stop-bg",options.theme.background);
  sess.stop.style.setProperty("--stop-fg",options.theme.foreground);
  sess.stop.style.fontFamily=options.fontFamily;sess.stop.style.fontSize=options.fontSize+"px";
  sess.stop.querySelector(".stop-title").textContent=t("sessionEnded")+(sess.error?": "+sess.error:"");
  sess.stop.querySelector('[data-stop-key="R"]').disabled=sess.restarting;
  sess.stop.querySelector('[data-stop-key="S"]').disabled=sess.saving;
}
function markDisconnected(id,error=""){
  const sess=state.sessions.get(id);if(!sess){if(!state.retired.has(id))state.pendingClosed.set(id,error);return;}
  if(!sess.connected)return;sess.connected=false;sess.error=error;sess.term.options.disableStdin=true;
  // Do not write UI instructions into the SSH output or the saved terminal buffer.
  renderStoppedSession(sess);sess.stop.classList.remove("hidden");
  document.querySelector(`.tab[data-session-id="${CSS.escape(id)}"]`)?.classList.add("disconnected");
  if(state.activeSession===id){
    switchSftpSession(null);setStatus(t("disconnected"),error||sess.title,"err");
    if(sess.host.contains(document.activeElement))sess.stop.focus({preventScroll:true});
  }
}
function terminalPlainText(term){
  function linesFrom(buffer){
    const lines=[];
    for(let i=0;i<buffer.length;i++){
      const line=buffer.getLine(i);if(!line)continue;
      const text=line.translateToString(!buffer.getLine(i+1)?.isWrapped);
      if(line.isWrapped&&lines.length)lines[lines.length-1]+=text;else lines.push(text);
    }
    while(lines.length&&lines[lines.length-1]==="")lines.pop();
    return lines;
  }
  const lines=linesFrom(term.buffer.normal);
  if(term.buffer.active.type==="alternate")lines.push(...linesFrom(term.buffer.active));
  return lines.length?lines.join("\r\n")+"\r\n":"";
}
async function saveStoppedTerminal(id){
  const sess=state.sessions.get(id);if(!sess||sess.connected||sess.saving)return;
  sess.saving=true;renderStoppedSession(sess);
  try{
    // A write callback ensures all queued SSH output has entered the xterm buffer.
    await new Promise(resolve=>sess.term.write("",resolve));
    if(state.sessions.get(id)!==sess)return;
    const text=terminalPlainText(sess.term),name=sess.title.replace(/[^\p{L}\p{N}_-]/gu,"_").slice(0,80)||"session";
    const path=await PickSaveFile("terminal_"+name+".txt");
    if(path){const token=beginStatusOperation("operationWorking",sess.title);try{await SaveTerminalOutput(path,text);endStatusOperation(token,[t("stopSaved"),sess.title,"ok"]);}finally{endStatusOperation(token);}}
  }catch(e){showError(t("stopSaveError"),e);}
  finally{if(state.sessions.get(id)===sess){sess.saving=false;renderStoppedSession(sess);if(state.activeSession===id)sess.stop.focus({preventScroll:true});}}
}
async function restartSession(old,auth=null){
  const s=state.sessions.get(old);if(!s||s.restarting||s.type==="ssh"&&state.connecting.has(s.profileID))return;
  s.restarting=true;if(s.type==="ssh")state.connecting.add(s.profileID);
  renderStoppedSession(s);updateChrome();
  let reconnectStatus=0;
  try{
    setStatus(t("stopRestarting"),s.title,"busy");reconnectStatus=statusRevision;
    const id=s.type==="ssh"?(auth?await ReconnectSessionWithSecret(old,auth.secret,auth.remember):await ReconnectSession(old)):await StartLocal(s.type);
    if(!state.sessions.has(old)){await CloseSession(id);return;}
    const active=state.activeSession===old,oldTab=document.querySelector(`.tab[data-session-id="${CSS.escape(old)}"]`);
    registerSession(id,s.title,s.type,s.profileID,active,oldTab);
    closeSessionUi(old,s.type!=="ssh");
  }catch(e){
    const c=classifyConnectionError(e);
    if(s.type==="ssh"&&state.sessions.get(old)===s&&(c.phase==="auth"||c.key==="authRejected"))openReconnectAuth(old,c);
    else if(c.key!=="interactiveCancelled")showError(t("reconnectFailed"),c.detail,t(c.key));
  }
  finally{
    if(auth)auth.secret="";
    if(s.type==="ssh")state.connecting.delete(s.profileID);
    if(state.sessions.get(old)===s){s.restarting=false;renderStoppedSession(s);}
    updateChrome();
    if(reconnectStatus===statusRevision)restoreCurrentStatus();
  }
}
function openReconnectAuth(id,reason){
  const sess=state.sessions.get(id),profile=state.profiles.find(p=>p.id===sess?.profileID);
  if(!sess||!profile)return;
  state.reconnectAuthId=id;
  document.getElementById("reconnectTarget").textContent=profile.name+" — "+profile.username+"@"+profile.host+":"+profile.port;
  document.getElementById("reconnectMessage").textContent=reason.key==="authRequired"?t(profile.authType==="key"?"keyNeeded":"authNeeded"):t(reason.key);
  document.getElementById("reconnectSecretLabel").textContent=t(profile.authType==="key"?"keyPassphrase":"srvPassword");
  document.getElementById("reconnectSecret").value="";
  document.getElementById("reconnectRemember").checked=false;
  const dlg=document.getElementById("dlgReconnectAuth");if(!dlg.open)dlg.showModal();
  document.getElementById("reconnectSecret").focus();
}
function clearReconnectAuth(){
  state.reconnectAuthId=null;document.getElementById("reconnectSecret").value="";document.getElementById("reconnectRemember").checked=false;
}
async function submitReconnectAuth(){
  const id=state.reconnectAuthId,field=document.getElementById("reconnectSecret");
  if(!id||!field.value){field.focus();return;}
  const auth={secret:field.value,remember:document.getElementById("reconnectRemember").checked};
  clearReconnectAuth();document.getElementById("dlgReconnectAuth").close();
  await restartSession(id,auth);
}
function showNextSSHQuestion(){
  if(state.activeSSHQuestion||!state.sshQuestionQueue.length)return;
  const q=state.sshQuestionQueue.shift();state.activeSSHQuestion=q;
  document.getElementById("sshQuestionTarget").textContent=q.title+" — "+q.address;
  document.getElementById("sshQuestionText").textContent=q.question;
  document.getElementById("sshQuestionAnswer").value="";
  document.getElementById("sshQuestionUse").classList.toggle("hidden",!q.canUsePassword);
  const dlg=document.getElementById("dlgSSHQuestion");if(!dlg.open)dlg.showModal();
  document.getElementById("sshQuestionAnswer").focus();
}
function closeSSHQuestion(id){
  state.sshQuestionQueue=state.sshQuestionQueue.filter(q=>q.id!==id);
  if(state.activeSSHQuestion?.id!==id)return;
  state.activeSSHQuestion=null;document.getElementById("sshQuestionAnswer").value="";
  const dlg=document.getElementById("dlgSSHQuestion");if(dlg.open)dlg.close();
  showNextSSHQuestion();
}
async function respondSSHQuestion(usePassword=false,cancel=false){
  const q=state.activeSSHQuestion;if(!q||q.responding)return;
  q.responding=true;
  const field=document.getElementById("sshQuestionAnswer"),text=usePassword||cancel?"":field.value;
  field.value="";
  try{await AnswerSSHQuestion(q.id,text,usePassword,cancel);}
  catch(e){if(!errorText(e).includes("INTERACTIVE_EXPIRED"))showError(t("error"),e);}
  finally{closeSSHQuestion(q.id);}
}
function showHome(){clearAttemptInput();state.activeAttempt=null;state.activeSession=null;state.forceHome=true;switchSftpSession(null);showPanel("servers");updateChrome();setStatus(t("ready"));}
function activateAttempt(id){
  const a=state.attempts.get(id);if(!a)return;
  if(state.activeAttempt!==id)clearAttemptInput();state.activeAttempt=id;state.activeSession=null;state.forceHome=true;switchSftpSession(null);updateChrome();renderAttempt(a);
}
function renderAttempt(a){
  if(state.activeAttempt!==a.id)return;
  const content=document.querySelector(".connection-content");content.dataset.phase=a.phase;
  document.getElementById("connectionTitle").textContent=a.profile.name;
  document.getElementById("connectionHost").textContent=`${a.profile.username||""}@${a.profile.host}:${a.profile.port}`;
  let message=t(a.key||"stageNetwork");if(a.phase==="auth"&&a.key==="authRequired")message=t(a.profile.authType==="key"?"keyNeeded":"authNeeded");
  document.getElementById("connectionMessage").textContent=message;
  const detail=document.getElementById("connectionDetails");detail.textContent=a.detail||"";detail.classList.toggle("hidden",!a.detail||a.key==="authRequired");
  const showAuth=a.phase==="auth";document.getElementById("connectionAuth").classList.toggle("hidden",!showAuth);
  document.getElementById("authLabel").textContent=t(a.profile.authType==="key"?"keyPassphrase":"srvPassword");
  const retry=document.getElementById("connectionRetry");retry.textContent=t(showAuth?"ctxConnect":"retry");retry.classList.toggle("hidden",a.phase==="busy");
  document.getElementById("connectionEdit").classList.toggle("hidden",a.phase==="busy");
  document.getElementById("connectionClose").textContent=t("close");
  setStatus(a.phase==="busy"?t("connecting"):showAuth?t("authTitle"):t("failure"),a.profile.name,a.phase==="busy"?"busy":showAuth?"busy":"err");
  if(showAuth)requestAnimationFrame(()=>{if(state.activeAttempt===a.id&&a.phase==="auth")document.getElementById("authSecret").focus();});
}
function removeAttempt(id,activateOther=true){
  const a=state.attempts.get(id);if(!a)return;
  state.attempts.delete(id);a.tab.remove();if(state.activeAttempt===id){state.activeAttempt=null;clearAttemptInput();if(activateOther)activateLastTab();}else updateChrome();
}
function makeAttempt(profile){
  let a=state.attempts.get(profile.id);if(a){a.profile=profile;a.tab.querySelector(".title").textContent=profile.name;a.tab.title=profile.name;return a;}
  a={id:profile.id,profile,phase:"busy",key:"stageNetwork",detail:""};
  a.tab=buildTab(profile.name,"ssh",()=>activateAttempt(a.id),()=>removeAttempt(a.id));a.tab.dataset.attemptId=a.id;a.tab.classList.add("connecting");
  state.attempts.set(a.id,a);document.getElementById("tabbar").appendChild(a.tab);return a;
}

function escapeHtml(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

function filterProfiles(q) {
  const ql=q.trim().toLowerCase();
  return state.profiles.filter(p=>!ql||[p.name,p.host,p.username,folderPath(p.folderId)].join(" ").toLowerCase().includes(ql));
}
function folderPath(id) {
  const parts=[],seen=new Set();while(id&&!seen.has(id)){seen.add(id);const f=state.folders.find(f=>f.id===id);if(!f)break;parts.unshift(f.name);id=f.parentId;}return parts.join(" / ");
}

function bindServerRowEvents(el,p) {
  const menu=[{label:t("ctxConnect"),run:()=>connectProfile(p.id)},{label:t("ctxEdit"),run:()=>openServerEditor(p)},{label:t("ctxDelete"),run:()=>confirmDlg(t("confirmDelete")+" "+p.name,()=>deleteProfile(p.id))}];
  el.tabIndex=0;
  el.addEventListener("click",()=>selectProfile(p.id));
  el.addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();connectProfile(p.id);}});
  el.addEventListener("dblclick",()=>connectProfile(p.id));
  el.addEventListener("contextmenu",e=>{e.preventDefault();selectProfile(p.id);showCtx(e.clientX,e.clientY,menu);});
}
function selectProfile(id) {
  state.selectedProfile=id;state.selectedFolder="";
  document.querySelectorAll("[data-profile-id]").forEach(el=>el.classList.toggle("selected",el.dataset.profileId===id));
  document.querySelectorAll("[data-folder-id]").forEach(el=>el.classList.remove("selected"));
  document.getElementById("panelConnect").disabled=!id;
}

function renderHomeCards(items,filter){
  const home=document.getElementById("homeServers");
  home.replaceChildren();
  document.getElementById("homeCount").textContent=filter?items.length+" / "+state.profiles.length:state.profiles.length;
  if(!items.length){const empty=document.createElement("p");empty.className="home-empty";empty.textContent=t(filter?"noServersFound":"emptyServers");home.appendChild(empty);return;}
  const groups=new Map();
  for(const p of items){
    const id=p.folderId||"";
    if(!groups.has(id))groups.set(id,{name:folderPath(id)||t("folderRoot"),profiles:[]});
    groups.get(id).profiles.push(p);
  }
  const collator=new Intl.Collator(state.settings.language||"ru",{numeric:true,sensitivity:"base"});
  for(const group of [...groups.values()].sort((a,b)=>collator.compare(a.name,b.name))){
    const section=document.createElement("section");section.className="home-group";
    const heading=document.createElement("h2");heading.innerHTML='<i class="glyph folder"></i><span></span>';heading.querySelector("span").textContent=group.name;
    const grid=document.createElement("div");grid.className="home-grid";
    for(const p of group.profiles.sort((a,b)=>collator.compare(a.name,b.name))){
      const card=document.createElement("div");card.className="server-card";card.dataset.profileId=p.id;
      card.innerHTML='<i class="glyph server"></i><span class="card-text"><span class="card-name"></span><span class="card-address"></span></span>';
      const address=p.username+"@"+p.host+":"+p.port;
      card.querySelector(".card-name").textContent=p.name;
      card.querySelector(".card-address").textContent=address;
      card.title=p.name+" — "+address;card.setAttribute("aria-label",card.title);
      bindServerRowEvents(card,p);grid.appendChild(card);
    }
    section.append(heading,grid);home.appendChild(section);
  }
}
function renderServerLists(filter = "") {
  // Both entry points search the same existing profiles and never create a second store.
  for(const id of ["serverSearch","homeSearch"]){const q=document.getElementById(id);if(q.value!==filter)q.value=filter;}
  const items=filterProfiles(filter),ul=document.getElementById("serverList");ul.innerHTML="";
  if(!items.length&&(filter||!state.folders.length)){const li=document.createElement("li");li.className="tree-empty";li.textContent=t(filter?"noServersFound":"emptyServers");ul.appendChild(li);}

  const validFolder=new Set(state.folders.map(f=>f.id));
  
  function row(p,depth){
    const li=document.createElement("li"),line=document.createElement("div");line.className="tree-line";line.dataset.profileId=p.id;line.style.paddingLeft=(depth*13+2)+"px";
    line.innerHTML='<span class="folder-toggle"></span><i class="glyph server"></i><span class="tree-title"></span>';
    line.querySelector(".tree-title").textContent=p.name;line.title=`${p.name} — ${p.username}@${p.host}:${p.port}`;
    bindServerRowEvents(line,p);li.appendChild(line);ul.appendChild(li);
  }
  const ancestor=new Set();
  for(const p of items){let id=p.folderId;const seen=new Set();while(id&&!seen.has(id)){seen.add(id);ancestor.add(id);id=state.folders.find(f=>f.id===id)?.parentId;}}
  function tree(parent,depth,seen=new Set()){
    for(const f of state.folders.filter(f=>(f.parentId||"")===parent&&!seen.has(f.id))){
      if(filter&&!ancestor.has(f.id))continue;
      const li=document.createElement("li"),line=document.createElement("div");line.className="tree-line";line.dataset.folderId=f.id;line.style.paddingLeft=(depth*13+2)+"px";
      const expanded=!!filter||!state.collapsedFolders.has(f.id);
      line.innerHTML=`<span class="folder-toggle">${expanded?"▾":"▸"}</span><i class="glyph folder"></i><span class="tree-title"></span>`;
      line.querySelector(".tree-title").textContent=f.name;line.title=folderPath(f.id);line.tabIndex=0;
      const select=()=>{state.selectedFolder=f.id;state.selectedProfile="";document.getElementById("panelConnect").disabled=true;document.querySelectorAll(".tree-line,.server-card").forEach(x=>x.classList.toggle("selected",x.dataset.folderId===f.id));};
      line.addEventListener("click",e=>{select();if(e.target.classList.contains("folder-toggle"))toggle();});
      function toggle(){if(state.collapsedFolders.has(f.id))state.collapsedFolders.delete(f.id);else state.collapsedFolders.add(f.id);renderServerLists(filter);}
      line.addEventListener("dblclick",toggle);line.addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();select();toggle();}});
      line.addEventListener("contextmenu",e=>{e.preventDefault();select();showCtx(e.clientX,e.clientY,[
        {label:t("addServer"),run:()=>openServerEditor(null)},
        {label:t("addFolder"),run:()=>createFolder()},
        {label:t("renameFolder"),run:()=>promptDlg(t("renameFolder"),f.name,async n=>{if(!n.trim())return;const folders=state.folders.map(v=>v.id===f.id?{...v,name:n.trim()}:v);await SaveStore(folders,state.profiles);state.folders=folders;renderServerLists(filter);})},
        {label:t("deleteFolder"),run:()=>{if(state.folders.some(x=>x.parentId===f.id)||state.profiles.some(x=>x.folderId===f.id)){showError(t("error"),t("folderNotEmpty"));return;}confirmDlg(t("confirmDelete")+" "+f.name,async()=>{const folders=state.folders.filter(x=>x.id!==f.id);await SaveStore(folders,state.profiles);state.folders=folders;state.selectedFolder="";renderServerLists(filter);});}}
      ]);});
      li.appendChild(line);ul.appendChild(li);
      if(expanded){tree(f.id,depth+1,new Set([...seen,f.id]));for(const p of items.filter(p=>p.folderId===f.id))row(p,depth+1);}
    }
  }
  tree("",0);
  for(const p of items.filter(p=>!p.folderId||!validFolder.has(p.folderId)))row(p,0);
  renderHomeCards(items,filter);
  if(state.selectedProfile&&items.some(p=>p.id===state.selectedProfile))selectProfile(state.selectedProfile);
  else {state.selectedProfile="";document.getElementById("panelConnect").disabled=true;if(state.selectedFolder)document.querySelectorAll("[data-folder-id]").forEach(e=>e.classList.toggle("selected",e.dataset.folderId===state.selectedFolder));}
}
function createFolder(){
  const parent=state.selectedFolder||"";
  promptDlg(t("folderPrompt"),"",async name=>{
    if(!name.trim())return;
    if(state.folders.some(f=>(f.parentId||"")===parent&&f.name.toLowerCase()===name.trim().toLowerCase())){showError(t("error"),t("folderDuplicate"));return;}
    const f={id:crypto.randomUUID(),name:name.trim(),parentId:parent};const folders=[...state.folders,f];await SaveStore(folders,state.profiles);state.folders=folders;state.selectedFolder=f.id;state.collapsedFolders.delete(parent);renderServerLists(document.getElementById("serverSearch").value);
  });
}

async function loadState(initial=false) {
  const data = await GetState();
  const info = await GetAppInfo();
  state.defaultLogDir = info.defaultLogDirectory || "";
  const wasCollapsed=state.settings.panelCollapsed;
  state.settings = data.settings || {};
  refreshAvailableTerminalFonts(state.settings.fontFamily);
  state.settings.panelCollapsed=initial?false:!!wasCollapsed;
  state.folders = data.folders || [];
  state.profiles = data.profiles || [];
  if (!state.settings.hotkeys) state.settings.hotkeys = {};
  applyTheme();
  applyPanelLayout();
  applyI18n();
  const q = document.getElementById("serverSearch").value || "";
  renderServerLists(q);
  setStatus(t("ready"), String(state.profiles.length));
  updateChrome();
}

function applyTheme(){
  const light=state.settings.theme==="light";document.body.className=light?"theme-light":"theme-dark";
  try{const action=light?window.runtime?.WindowSetLightTheme:window.runtime?.WindowSetDarkTheme;action?.();}catch(e){console.warn(e);}
}
function applyPanelLayout() {
  const sb = document.getElementById("sidebar");
  sb.classList.toggle("sidebar-left", state.settings.panelSide === "left");
  sb.classList.toggle("sidebar-right", state.settings.panelSide !== "left");
  sb.classList.toggle("collapsed", !!state.settings.panelCollapsed);
  const divider=document.getElementById("panelDivider");divider.classList.toggle("left",state.settings.panelSide==="left");divider.classList.toggle("collapsed",!!state.settings.panelCollapsed);
  document.documentElement.style.setProperty("--panel-width",Math.max(220,Math.min(520,state.settings.panelWidth||280))+"px");
  updatePanelLabels();
  if(!state.settings.panelCollapsed)requestSftpFollow();
}

function updatePanelLabels(){
  const collapsed=!!state.settings.panelCollapsed;const label=t(collapsed?"panelExpand":"panelCollapse");
  const btn=document.querySelector('[data-action="toggle-sidebar"]');btn.title=label;btn.setAttribute("aria-label",label);
  document.querySelector('[data-action="panel-toggle-menu"]').textContent=label;
}
async function persistPanel(collapsed, side) {
  const s = {
    ...state.settings,
    panelCollapsed: collapsed ?? state.settings.panelCollapsed,
    panelSide: side ?? state.settings.panelSide,
  };
  await SaveSettings(s);
  state.settings = s;
  applyPanelLayout();
}

async function connectProfile(id,auth=null){
  const p=state.profiles.find(x=>x.id===id);if(!p){showError(t("failure"),t("profileFailure"));return;}
  const previous=state.attempts.get(id)?.profile;if(auth&&previous&&["host","port","username","authType","keyPath"].some(k=>(previous[k]??"")!==(p[k]??"")))auth=null;
  if(state.connecting.has(id)){if(state.attempts.has(id))activateAttempt(id);return;}
  const a=makeAttempt(p);a.phase="busy";a.key="stageNetwork";a.detail="";a.tab.classList.remove("disconnected");a.tab.classList.add("connecting");
  state.connecting.add(id);activateAttempt(id);clearAttemptInput();
  try{
    const sessionId=auth?await ConnectProfileWithSecret(id,auth.secret,auth.remember,p):await ConnectProfile(id);
    if(state.attempts.get(id)!==a){state.retired.add(sessionId);state.pending.delete(sessionId);state.pendingClosed.delete(sessionId);state.pendingWarnings.delete(sessionId);await CloseSession(sessionId);return;}
    a.key="stageTerminal";renderAttempt(a);
    const active=state.activeAttempt===id;
    // Remove the provisional attempt only after the actual terminal has opened.
    registerSession(sessionId,p.name,"ssh",p.id,active,a.tab);
    state.attempts.delete(id);if(active)state.activeAttempt=null;updateChrome();
  }catch(e){
    if(state.attempts.get(id)!==a)return;
    if(!a.tab.isConnected)document.getElementById("tabbar").appendChild(a.tab);
    Object.assign(a,classifyConnectionError(e));a.tab.classList.toggle("connecting",a.phase==="auth");a.tab.classList.toggle("disconnected",a.phase==="error");
    renderAttempt(a);
  }finally{state.connecting.delete(id);updateChrome();}
}

function openServerEditor(profile) {
  state.editingProfile = profile ? { ...profile } : {
    id: crypto.randomUUID(), name: "", host: "", port: 22, username: "", authType: "password", folderId:state.selectedFolder,
  };
  const p = state.editingProfile;
  document.getElementById("srvError").classList.add("hidden");document.getElementById("srvError").classList.remove("success","info");
  document.getElementById("srvName").value = p.name || "";
  document.getElementById("srvHost").value = p.host || "";
  document.getElementById("srvPort").value = p.port || 22;
  document.getElementById("srvUser").value = p.username || "";
  document.getElementById("srvAuth").value = p.authType || "password";
  document.getElementById("srvPass").value = "";
  document.getElementById("srvKey").value = p.keyPath || "";
  const sel = document.getElementById("srvFolder");
  sel.innerHTML = `<option value="">${t("folderRoot")}</option>`;
  for (const f of state.folders) {
    const o = document.createElement("option");
    o.value = f.id;
    o.textContent = folderPath(f.id);
    sel.appendChild(o);
  }
  sel.value = p.folderId || "";
  applyI18n();
  toggleAuthRows(true);
  document.getElementById("dlgServer").showModal();document.getElementById("srvName").focus();
}

let keyInspectionSequence=0, previousAuthTarget="";
function toggleAuthRows(reset=false) {
  const key=document.getElementById("srvAuth").value==="key", path=document.getElementById("srvKey").value.trim();
  const target=key?"key:"+path:"password";
  if(reset||previousAuthTarget!==target)document.getElementById("srvPass").value="";
  previousAuthTarget=target;
  const passRow=document.getElementById("rowPass"),authRow=document.getElementById("rowAuth");
  const visible=show=>{passRow.classList.toggle("hidden",!show);authRow.classList.toggle("span-all",!show);};
  document.getElementById("srvPassLabel").textContent=key?t("keyPassphrase"):t("srvPassword");
  document.getElementById("rowKey").classList.toggle("hidden",!key);
  document.getElementById("rowKeyBtns").classList.toggle("hidden",!key);
  visible(!key);
  const seq=++keyInspectionSequence;
  if(key&&path)PrivateKeyNeedsPassphrase(path).then(encrypted=>{
    if(seq===keyInspectionSequence&&document.getElementById("srvAuth").value==="key"&&document.getElementById("srvKey").value.trim()===path)visible(encrypted===true);
  }).catch(()=>{}); // Validation errors are shown by the explicit Check / Connect action.
}
function serverSecretInput(){return document.getElementById("rowPass").classList.contains("hidden")?"":document.getElementById("srvPass").value;}

function readProfileFromForm() {
  const p = {...state.editingProfile};
  p.name = document.getElementById("srvName").value.trim();
  p.host = document.getElementById("srvHost").value.trim();
  p.port = Number(document.getElementById("srvPort").value);
  p.username = document.getElementById("srvUser").value.trim();
  p.authType = document.getElementById("srvAuth").value;
  p.keyPath = p.authType==="key"?document.getElementById("srvKey").value.trim():"";
  p.folderId = document.getElementById("srvFolder").value;
  return p;
}

function showFormError(msg) {
  const el = document.getElementById("srvError");
  el.textContent = msg;
  el.classList.remove("hidden","success","info");
}

async function saveServer() {
  const p = readProfileFromForm();
  if (!p.name || !p.host || !p.username || !Number.isInteger(p.port)||p.port<1||p.port>65535 || (p.authType==="key"&&!p.keyPath)) {
    showFormError(t("error") + ": " + t("srvName") + ", " + t("srvHost") + ", " + t("srvUser")+", "+t("srvPort")+(p.authType==="key"?", "+t("srvKey"):""));
    return;
  }
  const pass = serverSecretInput();
  let profiles = [...state.profiles];
  const idx = profiles.findIndex((x) => x.id === p.id);
  if (idx >= 0) profiles[idx] = p;
  else profiles.push(p);
  try {
    await SaveStore(state.folders, profiles);
    state.profiles=profiles;
    state.selectedProfile=p.id;
    renderServerLists(document.getElementById("serverSearch").value);
    if (pass) await SetProfileSecret(p.id, pass);
  } catch (e) {
    showFormError(t("saveFailed")+"\n"+errorText(e));
    return;
  }
  state.profiles = profiles;
  state.selectedProfile=p.id;
  renderServerLists(document.getElementById("serverSearch").value);
  document.getElementById("dlgServer").close();
}

async function testServer() {
  const p = readProfileFromForm();
  const pass = serverSecretInput();
  const buttons=document.querySelectorAll("#dlgServer button");buttons.forEach(b=>b.disabled=true);
  showFormError(t("checking"));document.getElementById("srvError").classList.add("info");
  const statusToken=beginStatusOperation("checking",p.name);
  try {
    await TestProfileDraft(p, pass);
    showFormError(t("testOk"));document.getElementById("srvError").classList.add("success");endStatusOperation(statusToken,[t("testOk"),"","ok"]);
  } catch (e) {
    const c=classifyConnectionError(e);showFormError(t(c.key)+"\n"+c.detail);endStatusOperation(statusToken,[t("testFail"),c.detail,"err"]);
  } finally {endStatusOperation(statusToken);buttons.forEach(b=>b.disabled=false);}
}

async function deleteProfile(id) {
  const profiles=state.profiles.filter(p=>p.id!==id);
  await SaveStore(state.folders,profiles);state.profiles=profiles;
  renderServerLists(document.getElementById("serverSearch").value);
}

function openSettingsDlg() {
  const s = state.settings;
  document.getElementById("settingsError").classList.add("hidden");
  document.getElementById("setLang").value = s.language || "ru";
  document.getElementById("setTheme").value = s.theme || "dark";
  document.getElementById("setTermTheme").value = s.termTheme || "dark";
  document.getElementById("setTermBackground").value = s.termBackground || "";
  document.getElementById("setTermForeground").value = s.termForeground || "";
  document.getElementById("setConfirmCloseSession").checked = s.confirmCloseSession!==false;
  document.getElementById("setConfirmExit").checked = s.confirmExit!==false;
  document.getElementById("setConfirmPaste").checked = s.confirmPaste!==false;
  document.getElementById("setFontSize").value = s.fontSize || 14;
  populateFontSelect(s.fontFamily || DEFAULT_TERMINAL_FONT);
  document.getElementById("setLogEnabled").checked = !!s.logEnabled;
  document.getElementById("setServerStyle").checked = s.serverStyle!==false;
  document.getElementById("setServerColors").checked = s.serverColors!==false;
  document.getElementById("setServerBold").checked = s.serverBold!==false;
  syncStyleControls();
  document.getElementById("setLogDir").value = s.logDirectory || state.defaultLogDir || "";
  document.getElementById("setKeepAlive").value = s.defaultKeepAlive ?? 30;
  document.getElementById("setPanelSide").value = s.panelSide || "right";
  const hk = s.hotkeys || {};
  document.getElementById("hkSearch").value = hk.search ?? "ctrl+shift+f";
  document.getElementById("hkNewConn").value = hk.newConn ?? "ctrl+shift+n";
  document.getElementById("hkReconnect").value = hk.reconnect ?? "ctrl+shift+r";
  document.getElementById("hkCloseTab").value = hk.closeTab ?? "ctrl+shift+w";
  document.getElementById("hkNextTab").value = hk.nextTab ?? "ctrl+tab";
  document.getElementById("hkPrevTab").value = hk.prevTab ?? "ctrl+shift+tab";
  if (!s.logDirectory && state.defaultLogDir) {
    document.getElementById("setLogDir").value = state.defaultLogDir;
  }
  switchSettingsTab("general");
  document.getElementById("dlgSettings").showModal();
}

function switchSettingsTab(name) {
  document.querySelectorAll(".settings-tabs button").forEach((b) => {
    b.classList.toggle("active", b.dataset.stab === name);
  });
  document.querySelectorAll("[data-stab-panel]").forEach((p) => {
    p.classList.toggle("hidden", p.dataset.stabPanel !== name);
  });
  if(name==="terminal")requestAnimationFrame(refreshPreview);
}

async function saveSettingsFromDialog() {
  const s = { ...state.settings };
  s.language = document.getElementById("setLang").value;
  s.theme = document.getElementById("setTheme").value;
  s.termTheme = document.getElementById("setTermTheme").value;
  s.termBackground = document.getElementById("setTermBackground").value;
  s.termForeground = document.getElementById("setTermForeground").value;
  s.confirmCloseSession = document.getElementById("setConfirmCloseSession").checked;
  s.confirmExit = document.getElementById("setConfirmExit").checked;
  s.confirmPaste = document.getElementById("setConfirmPaste").checked;
  s.fontSize = Number(document.getElementById("setFontSize").value);
  s.fontFamily = document.getElementById("setFontFamily").value;
  s.logEnabled = document.getElementById("setLogEnabled").checked;
  s.serverStyle = document.getElementById("setServerStyle").checked;
  s.serverColors = document.getElementById("setServerColors").checked;
  s.serverBold = document.getElementById("setServerBold").checked;
  const logPath = document.getElementById("setLogDir").value.trim();
  s.logDirectory = logPath === state.defaultLogDir ? "" : logPath;
  const keepAlive=document.getElementById("setKeepAlive");
  if(keepAlive.value.trim()===""||!keepAlive.checkValidity())throw Error(t("keepAlive")+": 0–86400");
  s.defaultKeepAlive = Number(keepAlive.value);
  s.panelSide = document.getElementById("setPanelSide").value || "right";
  s.hotkeys = {
    search: document.getElementById("hkSearch").value.trim(),
    newConn: document.getElementById("hkNewConn").value.trim(),
    reconnect: document.getElementById("hkReconnect").value.trim(),
    closeTab: document.getElementById("hkCloseTab").value.trim(),
    nextTab: document.getElementById("hkNextTab").value.trim(),
    prevTab: document.getElementById("hkPrevTab").value.trim(),
  };
  validateTabHotkeys(s.hotkeys);
  await SaveSettings(s);
  state.settings = s;
  applyTheme();
  applyPanelLayout();
  applyI18n();
  bindHotkeys();
  for (const [, sess] of state.sessions) {
    Object.assign(sess.term.options, termOpts());
    applyServerStyle(sess.host,s);if(!sess.connected)renderStoppedSession(sess);
    sess.term.refresh(0, sess.term.rows-1);if(sess.host.offsetWidth)sess.fit.fit();
  }
  document.getElementById("dlgSettings").close();
  if(state.activeAttempt)renderAttempt(state.attempts.get(state.activeAttempt));
  disposePreview();
  renderServerLists(document.getElementById("serverSearch").value);
}

function formatSize(n) {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

function formatDate(unix) {
  if (!unix) return "";
  const d=new Date(unix*1000),pad=n=>String(n).padStart(2,"0"),time=pad(d.getHours())+":"+pad(d.getMinutes());return state.settings.language==="en"?`${pad(d.getMonth()+1)}/${pad(d.getDate())} ${time}`:`${pad(d.getDate())}.${pad(d.getMonth()+1)} ${time}`;
}

function showPanel(panel) {
  invalidateSftpFollow();
  state.activePanel=panel;
  document.querySelectorAll("#sidebar .sidebar-tabs button").forEach(b=>b.classList.toggle("active",b.dataset.panel===panel));
  document.getElementById("panelServers").classList.toggle("hidden",panel!=="servers");
  document.getElementById("panelSftp").classList.toggle("hidden",panel!=="sftp");
  if(panel==="sftp"){renderSftp();requestSftpFollow();}
}
function switchSftpSession(id) {
  invalidateSftpFollow();
  state.sftpEpoch++;state.activeSftpSession=id;
  if(id&&!state.sftpStates.has(id))state.sftpStates.set(id,{path:".",selection:new Set(),anchor:null,sortKey:"name",sortDir:1,loaded:false});
  const data=state.sftpStates.get(id);if(data){data.selection=new Set();data.anchor=null;data.loaded=false;data.loading=false;}
  document.getElementById("sftpBody").innerHTML="";document.getElementById("sftpError").classList.add("hidden");
  document.getElementById("sftpPathLabel").textContent=data?.path||".";
  refreshSftpButtons();updateSftpSort();renderFolderTransfer();
  if(state.activePanel==="sftp"){renderSftp();requestSftpFollow();}
}
function sftpContext(){
 const id=state.activeSftpSession,s=state.sessions.get(id);
 return id&&!state.forceHome&&state.activeSession===id&&s?.type==="ssh"&&s.connected?{id,s,data:state.sftpStates.get(id)}:null;
}
// OSC 7 may be emitted by shells on systems without Linux /proc. Only accept
// an absolute file URI explicitly naming this SSH profile's host: a different
// host (e.g. SSH started inside the terminal) is not this SFTP connection.
function reportedWorkingDir(session,data){
  try{
    if(!/^file:\/\//i.test(data))return null;
    const url=new URL(data),host=session.profileHost;
    if(!host||!url.hostname||url.hostname.toLowerCase()!==host.toLowerCase()||url.username||url.password||url.search||url.hash)return null;
    const path=decodeURIComponent(url.pathname);
    return path.startsWith("/")&&!path.includes("\0")?path:null;
  }catch{return null;}
}
function followSftpContext(){
  return state.sftpFollow&&state.activePanel==="sftp"&&!state.settings.panelCollapsed?sftpContext():null;
}
function followSftpBlocked(){
  return !!state.folderTransfer?.running||!!state.sftpPicking||!!document.querySelector("dialog[open]")||!document.getElementById("ctxMenu").classList.contains("hidden");
}
function invalidateSftpFollow(){
  clearTimeout(state.sftpFollowTimer);state.sftpFollowTimer=null;
  state.sftpFollowGeneration++;
}
function renderSftpFollowControl(){
  const c=sftpContext(),checkbox=document.getElementById("sftpFollow"),status=document.getElementById("sftpFollowStatus");
  checkbox.checked=state.sftpFollow;checkbox.disabled=!c;
  status.textContent=state.sftpFollow&&c?.data.followUnavailable?t("sftpFollowUnavailable"):"";
  status.classList.toggle("hidden",!status.textContent);
}
function requestSftpFollow(id=null){
  const c=followSftpContext();
  if(!c||id&&c.id!==id)return;
  const now=Date.now();
  if(!c.data.followPending)c.data.followSince=now;
  c.data.followPending=true;
  if(c.data.followBusy||followSftpBlocked()||c.data.loading)return;
  clearTimeout(state.sftpFollowTimer);
  // Debounce normal terminal bursts but keep a 2.5-second trailing maximum
  // and at most one query start every two seconds per active connection.
  const delay=Math.max(0,2000-(now-(c.data.followStarted||0)),Math.min(500,2500-(now-c.data.followSince)));
  state.sftpFollowTimer=setTimeout(()=>{state.sftpFollowTimer=null;void followSftpDirectory(c.id);},delay);
}
async function followSftpDirectory(id){
  const c=followSftpContext();
  if(!c||c.id!==id||!c.data.followPending||c.data.followBusy||followSftpBlocked()||c.data.loading)return;
  const data=c.data,epoch=state.sftpEpoch,generation=state.sftpFollowGeneration;
  const valid=()=>followSftpContext()?.data===data&&state.sftpFollowGeneration===generation&&state.sftpEpoch===epoch&&!followSftpBlocked();
  data.followPending=false;data.followBusy=true;data.followStarted=Date.now();
  let fallback=null;
  const consumeFallback=()=>{if(fallback&&c.s.oscCwd===fallback)c.s.oscCwd=null;};
  try{
    let path;
    // A successful authoritative lookup supersedes reports already received:
    // even an OSC 7 arriving during the lookup may predate the server's cwd
    // sample. Only an explicit report received afterward can be a new fallback.
    try{path=await TerminalWorkingDir(id);c.s.oscCwd=null;}
    catch{fallback=c.s.oscCwd;path=fallback?.path;}
    if(!valid())return;
    if(!path||!path.startsWith("/"))throw Error("Terminal directory unavailable");
    data.followUnavailable=false;
    // Manual SFTP browsing and selection must survive an unchanged cwd.
    if((path===data.followPath||path===data.path)&&data.loaded){consumeFallback();data.followPath=path;renderSftpFollowControl();return;}
    // Keep the existing SFTP listing usable when the shell cwd is inaccessible
    // to the SFTP subsystem; apply the new directory only after a successful list.
    const result=await SftpList(id,path);
    if(!valid())return;
    // Input or a newer OSC 7 report can supersede the fallback while listing.
    if(fallback&&c.s.oscCwd!==fallback)throw Error("Terminal directory unavailable");
    consumeFallback();
    data.followPath=path;
    if(result.path!==data.path||!data.loaded){
      const nextEpoch=++state.sftpEpoch;
      data.path=result.path;data.items=result.items||[];data.selection=new Set();data.anchor=null;data.loaded=true;
      document.getElementById("sftpPathLabel").textContent=result.path;
      document.getElementById("sftpError").classList.add("hidden");
      refreshSftpButtons();updateSftpSort();renderSftpRows(c,nextEpoch);
    }
    renderSftpFollowControl();
  }catch{
    if(valid()){consumeFallback();data.followUnavailable=true;renderSftpFollowControl();}
  }finally{
    data.followBusy=false;
    if(data.followPending)requestSftpFollow(id);
  }
}
function refreshSftpButtons() {
  const c=sftpContext(),selected=c?.data.selection.size;
  renderSftpFollowControl();
  for(const a of ["sftp-refresh","sftp-up","sftp-upload","sftp-upload-folder","sftp-download-sel","sftp-delete-sel"]){
    const b=document.querySelector(`[data-action="${a}"]`);
    b.disabled=!c||(a==="sftp-up"&&[".","/"].includes(c.data.path))||(["sftp-upload","sftp-upload-folder","sftp-download-sel","sftp-delete-sel"].includes(a)&&!!state.folderTransfer?.running)||(["sftp-upload","sftp-upload-folder"].includes(a)&&!c.data.loaded)||(a==="sftp-download-sel"&&!selected)||(a==="sftp-delete-sel"&&!selected);
  }
}
function updateSftpSort(){
  const c=sftpContext(),key=c?.data.sortKey||"name",dir=c?.data.sortDir||1;
  for(const btn of document.querySelectorAll(".sftp-sort")){
    const active=btn.dataset.sort===key;
    btn.disabled=!c?.data.loaded;
    btn.closest("th").setAttribute("aria-sort",active?(dir===1?"ascending":"descending"):"none");
    btn.querySelector(".sort-indicator").textContent=active?(dir===1?"▴":"▾"):"";
  }
}
function sortedSftpItems(data){
  const collator=new Intl.Collator(state.settings.language||"ru",{numeric:true,sensitivity:"base"});
  return [...data.items].sort((a,b)=>{
    if(a.isDir!==b.isDir)return a.isDir?-1:1;
    const byName=collator.compare(a.name,b.name)||a.name.localeCompare(b.name);
    let primary=byName;
    if(data.sortKey==="size"&&!a.isDir)primary=a.size-b.size;
    else if(data.sortKey==="mtime")primary=a.mtime-b.mtime;
    // Directory sizes are not displayed, so keep folders alphabetical when sorting by file size.
    if(data.sortKey==="size"&&a.isDir)return byName;
    return primary*data.sortDir||byName;
  });
}
function sortSftp(key){
  const c=sftpContext();if(!c?.data.loaded)return;
  c.data.sortDir=c.data.sortKey===key?-c.data.sortDir:1;c.data.sortKey=key;
  updateSftpSort();renderSftpRows(c,state.sftpEpoch);
}
function parentRemote(path){if(path==="."||path==="/")return path;const clean=path.replace(/\/+$/,"");const p=clean.lastIndexOf("/");return p<0?".":p===0?"/":clean.slice(0,p);}
function navigateSftpParent(){
  const c=sftpContext();if(!c||[".","/"].includes(c.data.path))return;
  c.data.path=parentRemote(c.data.path);renderSftp();
}
function remoteJoin(dir,name){return dir==="."?name:dir==="/"?"/"+name:dir.replace(/\/+$/,"")+"/"+name;}
async function renderSftp() {
  const epoch=++state.sftpEpoch,c=sftpContext(),body=document.getElementById("sftpBody");body.innerHTML="";
  const error=document.getElementById("sftpError");error.classList.add("hidden");error.textContent="";
  if(!c){document.getElementById("sftpPathLabel").textContent=t("noSsh");refreshSftpButtons();updateSftpSort();return;}
  c.data.selection=new Set();c.data.anchor=null;c.data.loaded=false;c.data.loading=true;document.getElementById("sftpPathLabel").textContent=c.data.path;refreshSftpButtons();updateSftpSort();
  const path=c.data.path;
  try {
    const result=await SftpList(c.id,path);
    if(epoch!==state.sftpEpoch||sftpContext()?.id!==c.id||c.data.path!==path)return;
    c.data.path=result.path;c.data.items=result.items||[];c.data.loaded=true;document.getElementById("sftpPathLabel").textContent=result.path;refreshSftpButtons();updateSftpSort();renderSftpRows(c,epoch);
  }catch(e){if(epoch===state.sftpEpoch){error.textContent=errorText(e);error.classList.remove("hidden");showOperationStatus(t("error"),errorText(e),"err");}}
  finally{if(epoch===state.sftpEpoch){c.data.loading=false;if(c.data.followPending)requestSftpFollow(c.id);}}
}
function selectFileRow(data,items,it,event){
  const paths=items.map(x=>x.path);
  const multi=event.ctrlKey||event.metaKey;
  if(event.shiftKey&&paths.includes(data.anchor)){
    const a=paths.indexOf(data.anchor),b=paths.indexOf(it.path);
    if(!multi)data.selection.clear();
    for(const p of paths.slice(Math.min(a,b),Math.max(a,b)+1))data.selection.add(p);
  }else if(multi){
    if(data.selection.has(it.path))data.selection.delete(it.path);else data.selection.add(it.path);
    data.anchor=it.path;
  }else{
    data.selection=new Set([it.path]);data.anchor=it.path;
  }
}
function selectedRemote(c){return sortedSftpItems(c.data).filter(it=>c.data.selection.has(it.path));}
function fileRow(it){
  const tr=document.createElement("tr");tr.dataset.path=it.path;
  tr.innerHTML=`<td><i class="glyph ${it.isDir?"folder":"terminal"}"></i>${escapeHtml(it.name)}</td><td>${it.isDir?"—":formatSize(it.size)}</td><td>${formatDate(it.mtime)}</td>`;
  tr.title=it.name+" — "+(it.mtime?new Date(it.mtime*1000).toLocaleString():"");
  return tr;
}
function markSelectedRows(body,selection){
  for(const row of body.querySelectorAll("tr[data-path]"))row.classList.toggle("selected",selection.has(row.dataset.path));
}
function renderSftpRows(c,epoch){
    const body=document.getElementById("sftpBody");body.replaceChildren();
    if(![".","/"].includes(c.data.path)){
      const tr=document.createElement("tr");tr.className="sftp-parent";tr.tabIndex=0;
      tr.innerHTML='<td><i class="glyph parent-up"></i>..</td><td></td><td></td>';
      tr.title=t("parentFolder");tr.setAttribute("aria-label",tr.title);
      const up=()=>{if(epoch===state.sftpEpoch&&sftpContext()?.id===c.id)navigateSftpParent();};
      tr.addEventListener("click",up);
      tr.addEventListener("keydown",e=>{if(["Enter"," "].includes(e.key)){e.preventDefault();up();}});
      // The parent entry is navigation only, never a selectable remote file.
      tr.addEventListener("contextmenu",e=>e.preventDefault());
      body.appendChild(tr);
    }
    const items=sortedSftpItems(c.data);
    for(const it of items){
      const tr=fileRow(it);
      tr.classList.toggle("selected",c.data.selection.has(it.path));
      function choose(e){
        if(epoch!==state.sftpEpoch||sftpContext()?.id!==c.id)return;
        selectFileRow(c.data,items,it,e);
        markSelectedRows(body,c.data.selection);refreshSftpButtons();
      }
      tr.addEventListener("click",choose);
      tr.addEventListener("dblclick",e=>{if(!e.ctrlKey&&!e.shiftKey&&it.isDir&&epoch===state.sftpEpoch&&sftpContext()?.id===c.id){c.data.path=it.path;renderSftp();}});
      tr.addEventListener("contextmenu",e=>{
        e.preventDefault();
        if(!c.data.selection.has(it.path))choose({});
        showSftpCtx(e.clientX,e.clientY,c,selectedRemote(c));
      });
      body.appendChild(tr);
    }
}

function showSftpCtx(x,y,c,selected){
  if(state.folderTransfer?.running||!selected.length)return;
  const items=[{label:t("download"),run:()=>sftpDownload(c.id,selected)}];
  if(selected.length===1){
    const it=selected[0];
    items.push({label:t("ctxRename"),run:()=>sftpRename(c.id,it)},{label:t("ctxChmod"),run:()=>sftpChmod(c.id,it)});
  }
  items.push({label:t("delete"),run:()=>confirmSftpDelete(c.id,selected)});
  showCtx(x,y,items);
}
function confirmSftpDelete(sid,items){
  const c=sftpContext();if(c?.id!==sid||!items.length)return;
  const dirs=items.filter(it=>it.isDir).length;
  const key=items.length===1?(dirs?"confirmDeleteFolder":"confirmDeleteFile"):(dirs===0?"confirmDeleteFiles":dirs===items.length?"confirmDeleteFolders":"confirmDeleteMixed");
  confirmDlg(t(key)+" "+c.s.title+" — "+items.map(it=>it.path).join("\n"),async()=>{
    try{await withSftpOperationStatus(c.s.title,async()=>{for(const it of items){requireSftp(sid);await SftpDelete(sid,it.path);}});}
    finally{if(sftpContext()?.id===sid)await renderSftp();}
  });
}
function requireSftp(sid){const c=sftpContext();if(c?.id!==sid)throw Error(t("noSsh"));return c;}

function showCtx(x, y, entries) {
  const m = document.getElementById("ctxMenu");
  m.innerHTML = "";
  for (const e of entries) {
    const b = document.createElement("button");
    b.textContent = e.label;
    b.addEventListener("click", () => {m.classList.add("hidden");Promise.resolve().then(e.run).catch(err=>showError(t("error"),err));});
    m.appendChild(b);
  }
  m.style.left = `${x}px`;
  m.style.top = `${y}px`;
  m.classList.remove("hidden");
  m.style.left=Math.max(0,Math.min(x,innerWidth-m.offsetWidth))+"px";
  m.style.top=Math.max(0,Math.min(y,innerHeight-m.offsetHeight))+"px";
}

function promptDlg(title, initial, cb) {
  state.promptCb = cb;
  document.getElementById("dlgPromptTitle").textContent = title;
  document.getElementById("dlgPromptValue").value = initial || "";
  document.getElementById("dlgPrompt").showModal();document.getElementById("dlgPromptValue").focus();document.getElementById("dlgPromptValue").select();
}

function confirmDlg(text, cb, cancelCb=null) {
  state.confirmCb = cb;state.confirmCancelCb=cancelCb;
  document.getElementById("dlgConfirmText").textContent = text;
  document.getElementById("dlgConfirm").showModal();
}

function importModeReplace() {
  return document.getElementById("importModeReplace").checked;
}

function importDupChoice() {
  return document.querySelector('input[name="importDup"]:checked')?.value || "skip";
}

function syncImportDupBlock() {
  const append = !importModeReplace();
  document.getElementById("importDupBlock").classList.toggle("hidden", !append);
}

function openImportDlg() {
  document.getElementById("importModeAppend").checked = true;
  document.getElementById("importDupAsk").checked = true;
  document.getElementById("importPreviewLine").classList.add("hidden");
  document.getElementById("importPreviewLine").classList.remove("form-error");
  syncImportDupBlock();
  document.getElementById("dlgImport").showModal();
}

function formatImportResult(res) {
  const parts = [];
  if (res.profilesAdded) parts.push(`+${res.profilesAdded}`);
  if (res.profilesUpdated) parts.push(`~${res.profilesUpdated}`);
  if (res.profilesSkipped) parts.push(`−${res.profilesSkipped}`);
  if(res.foldersAdded)parts.push(`${t("addFolder")}: +${res.foldersAdded}`);
  return parts.join(" ") || "0";
}

async function commitImport(path, replace, dupPolicy, confirmation="") {
  const token=beginStatusOperation("operationWorking",t("importDone"));
  try{
    const res = replace ? await ImportConfirmedReplacement(path,confirmation) : await ImportFromPath(path,false,dupPolicy);
    document.getElementById("dlgImport").close();
    document.getElementById("dlgImportDup").close();
    await loadState();
    endStatusOperation(token,[`${t("importDone")} (${res.formatLabel})`,formatImportResult(res),"ok"]);
  }finally{endStatusOperation(token);}
}

async function pickAndImport() {
  const el=document.getElementById("importPreviewLine");
  try{
    const replace=importModeReplace(),path=await PickImportFile();if(!path)return;
    const preview=await PreviewImportPath(path,!replace);
    el.textContent=t("importPreview").replace("{fmt}",preview.formatLabel).replace("{n}",String(preview.profileCount))+" · "+t("addFolder")+": "+preview.folderCount;
    el.classList.remove("hidden","form-error");
    if(replace){
      const warning=t("importReplaceWarning").replace("{old}",String(preview.existingProfileCount)).replace("{new}",String(preview.profileCount));
      confirmDlg(warning,async()=>{
        try{await commitImport(path,true,"skip",preview.confirmation);}
        catch(e){showImportError(e);}
      });
      document.querySelector('#dlgConfirm [data-action="confirm-no"]').focus();
      return;
    }
    let policy=importDupChoice();
    if(policy==="ask"&&preview.conflictCount>0){
      state.importJob={path,replace};
      document.getElementById("importDupText").textContent=t("importDupPrompt").replace("{n}",String(preview.conflictCount));
      document.getElementById("dlgImportDup").showModal();return;
    }
    await commitImport(path,replace,policy==="ask"?"skip":policy);
  }catch(e){showImportError(e);}
}

function showImportError(e){
  const el=document.getElementById("importPreviewLine"),detail=errorText(e);
  const message=detail.includes("NEPHILTERM_JSON_FORMAT:")?t("importInvalidJSON"):detail.includes("IMPORT_PREVIEW_CHANGED")?t("importPreviewChanged"):detail;
  el.textContent=message;el.classList.remove("hidden");el.classList.add("form-error");showOperationStatus(t("error"),message,"err");
}

async function importDupResolve(policy) {
  const job = state.importJob;
  state.importJob = null;
  document.getElementById("dlgImportDup").close();
  if (!job) return;
  try {
    await commitImport(job.path, job.replace, policy);
  } catch (e) {
    showError(t("error"),e);
  }
}

function renderFolderTransfer(){
  const job=state.folderTransfer,box=document.getElementById("sftpTransfer");
  box.classList.toggle("hidden",!job);
  if(!job)return;
  document.querySelector("[data-action=sftp-transfer-dismiss]").classList.toggle("hidden",job.running);
  const title=document.getElementById("sftpTransferTitle");title.textContent=t(job.direction==="upload"?"transferUploading":"transferDownloading")+" — "+job.title;title.title=title.textContent;
  const bar=document.getElementById("sftpTransferBar"),info=document.getElementById("sftpTransferInfo"),current=document.getElementById("sftpTransferCurrent");
  bar.classList.toggle("hidden",(!job.running&&!job.result)||job.confirming);
  if(job.result){
    bar.value=100;
    info.textContent=t("folderComplete")+" · 100% · "+t("folderFiles")+": "+job.result.files+" · "+t("folderDirs")+": "+job.result.directories+" · "+formatSize(job.result.bytes);
    const skipped=job.result.skipped||0;
    current.textContent=[skipped?t("folderSkipped")+": "+skipped+(job.result.skippedPaths?.length?" — "+job.result.skippedPaths.join(", "):""):"",job.result.skippedConflicts?t("skippedConflicts")+": "+job.result.skippedConflicts:""].filter(Boolean).join(" · ");
  }else if(job.cancelled){
    info.textContent=t("transferCancelled");current.textContent="";
  }else if(job.confirming){
    info.textContent=t("transferAwaiting");current.textContent="";
  }else if(job.error){
    info.textContent=t("folderIncomplete");current.textContent=job.error;
  }else{
    const p=job.progress;
    if(!p||p.phase==="scan"){bar.removeAttribute("value");info.textContent=t("folderScan");current.textContent="";}
    else{
      const ratio=p.totalBytes>0?p.bytes/p.totalBytes:p.totalFiles>0?p.files/p.totalFiles:0;
      bar.value=Math.max(0,Math.min(100,ratio*100));info.textContent=Math.floor(bar.value)+"% · "+t("folderFiles")+": "+p.files+" / "+p.totalFiles+" · "+formatSize(p.bytes)+" / "+formatSize(p.totalBytes);
      current.textContent=p.current||"";
    }
  }
  box.classList.toggle("transfer-error",!!job.error);
}
function dialogChoice(dialog){
  return new Promise(resolve=>{
    dialog.addEventListener("close",()=>resolve(dialog.returnValue),{once:true});
    dialog.returnValue="cancel";dialog.showModal();
  });
}
function displayTransferFile(element,info){
  element.replaceChildren();
  const file=document.createElement("strong");file.className="transfer-file-path";file.textContent=info.path;
  element.append(file);
  const fields=[[t("colSize"),formatSize(info.size)+" ("+info.size.toLocaleString()+" "+t("bytesUnit")+")"],[t("colDate"),new Date(info.mtime*1000).toLocaleString(state.settings.language==="en"?"en-US":"ru-RU")]];
  if(info.remote)fields.push([t("ctxChmod"),info.mode],[t("transferOwner"),info.uid+" / "+info.gid]);
  const dl=document.createElement("dl");
  for(const [label,value] of fields){
    const dt=document.createElement("dt"),dd=document.createElement("dd");dt.textContent=label;dd.textContent=value;dl.append(dt,dd);
  }
  element.append(dl);
}
async function chooseConflict(conflict,index,count,title){
  const dialog=document.getElementById("dlgSftpConflict");
  document.getElementById("conflictCount").textContent=title+" · "+(index+1)+" / "+count;
  displayTransferFile(document.getElementById("conflictSource"),conflict.source);
  displayTransferFile(document.getElementById("conflictDestination"),conflict.destination);
  const all=document.getElementById("conflictAll");all.checked=false;all.closest("label").classList.toggle("hidden",index===count-1);
  const decision=await dialogChoice(dialog);return {decision,all:all.checked};
}
async function runTransfer(sid,direction,sources,destination,saveAs=false){
  if(state.folderTransfer?.running||!sources.length)return;
  const c=requireSftp(sid),transferId=crypto.randomUUID();
  const job={id:transferId,sid,title:c.s.title,direction,running:true,progress:null};
  state.folderTransfer=job;refreshSftpButtons();renderFolderTransfer();
  const statusToken=beginStatusOperation(direction==="upload"?"transferUploading":"transferDownloading",job.title);
  try{
    const preview=await SftpPreviewTransfer(sid,direction,sources,destination,saveAs);
    requireSftp(sid);
    const conflicts=preview.conflicts||[],replace=[];
    let policy=null;
    for(let i=0;i<conflicts.length;i++){
      const conflict=conflicts[i];
      if(!policy){
        job.confirming=true;renderFolderTransfer();
        const choice=await chooseConflict(conflict,i,conflicts.length,job.title);
        if(!["replace","skip"].includes(choice.decision)){job.cancelled=true;return;}
        if(choice.all)policy=choice.decision;
        if(choice.decision==="replace")replace.push(conflict.destination.path);
      }else if(policy==="replace")replace.push(conflict.destination.path);
    }
    requireSftp(sid);job.confirming=false;renderFolderTransfer();
    job.result=await SftpBatchTransfer(sid,direction,sources,destination,saveAs,preview.token,replace,transferId);
  }catch(e){job.error=errorText(e);endStatusOperation(statusToken);showError(t("folderIncomplete"),e);}
  finally{
    job.running=false;job.confirming=false;
    endStatusOperation(statusToken,job.result?[t("folderComplete"),job.title,"ok"]:job.cancelled?[t("transferCancelled"),job.title,""]:null);
    if(state.activePanel==="sftp"&&sftpContext()?.id===sid&&direction==="upload")await renderSftp();
    // The global transfer lock suspended following on every session, including
    // one activated during the transfer. Resume whichever tab is now active.
    refreshSftpButtons();renderFolderTransfer();requestSftpFollow();
  }
}
async function sftpDownload(sid,items){
  requireSftp(sid);
  if(!items.length)return;
  const saveAs=items.length===1&&!items[0].isDir;
  const local=await pickSftpPath(()=>saveAs?PickSaveFile(items[0].name):PickFolder());
  if(local){requireSftp(sid);await runTransfer(sid,"download",items.map(it=>it.path),local,saveAs);}
}

async function pickSftpPath(picker){
  if(state.sftpPicking)return null;
  state.sftpPicking=true;
  try{return await picker();}
  finally{state.sftpPicking=false;requestSftpFollow();}
}

async function sftpRename(sid,it){
  requireSftp(sid);
  promptDlg(t("ctxRename"),it.name,async n=>{
    if(!n||n===it.name)return;const c=requireSftp(sid);
    if(/[\/\\]/.test(n)||n==="."||n==="..")throw Error("Invalid file name");
    await withSftpOperationStatus(c.s.title,()=>SftpRename(sid,it.path,remoteJoin(parentRemote(it.path),n)));renderSftp();
  });
}

async function sftpChmod(sid,it){
  requireSftp(sid);promptDlg(t("ctxChmod"),"755",async m=>{if(!m)return;const c=requireSftp(sid);if(!/^[0-7]{3,4}$/.test(m))throw Error("Invalid octal mode");await withSftpOperationStatus(c.s.title,()=>SftpChmod(sid,it.path,m));renderSftp();});
}


const legacyHotkeys=["search","newConn","reconnect","closeTab"];
const clipboardHotkeys=["ctrl+c","ctrl+v","ctrl+shift+c","ctrl+shift+v"];
// Canonicalize letters entered in either English or Russian to the same
// physical key. Tab, arrows, function keys and other shortcuts keep their names.
const russianHotkeyKeys="ёйцукенгшщзхъфывапролджэячсмитьбю";
const latinHotkeyKeys="`qwertyuiop[]asdfghjkl;'zxcvbnm,.";
const hotkeyPunctuationCodes={"`":"Backquote","[":"BracketLeft","]":"BracketRight",";":"Semicolon","'":"Quote",",":"Comma",".":"Period"};
const shiftedHotkeyKeys={"~":"`","{":"[","}":"]",":":";",'"':"'","<":",",">":"."};
function hotkeyKey(key){
  if(!key)return "";
  if(key.length!==1)return key;
  const index=russianHotkeyKeys.indexOf(key);
  return index>=0?latinHotkeyKeys[index]:(shiftedHotkeyKeys[key]||key);
}
function hotkeySignature(combo){
  const parts=(combo||"").toLowerCase().split("+").map(s=>s.trim()).filter(Boolean),key=hotkeyKey(parts.pop());
  if(!key)return "";
  return [...["ctrl","shift","alt","meta"].filter(mod=>parts.includes(mod)),key].join("+");
}
function validateTabHotkeys(hk){
  const used=new Set([...clipboardHotkeys,...legacyHotkeys.map(name=>hotkeySignature(hk[name]))]);
  for(const name of ["nextTab","prevTab"]){
    const signature=hotkeySignature(hk[name]);
    if(!signature)continue;
    if(used.has(signature))throw Error(t("hkCollision")+": "+hk[name]);
    used.add(signature);
  }
}
function matchHotkey(e,combo,allowRepeat=false){
 if(!combo)return false;
 const parts=combo.toLowerCase().split("+").map(s=>s.trim()).filter(Boolean),key=hotkeyKey(parts.pop());
 if(!key||(!allowRepeat&&e.repeat))return false;
 const physical=/^[a-z]$/.test(key)?"Key"+key.toUpperCase():key.length===1?hotkeyPunctuationCodes[key]:null;
 const keyMatches=physical&&e.code&&e.code!=="Unidentified"?e.code===physical:hotkeyKey(e.key.toLowerCase())===key;
 return parts.includes("ctrl")===e.ctrlKey&&parts.includes("shift")===e.shiftKey&&parts.includes("alt")===e.altKey&&parts.includes("meta")===e.metaKey&&keyMatches;
}

function bindHotkeys() {
  window._hk = state.settings.hotkeys || {};
}

async function startLocalShell(shell){
 try{setStatus(t("connecting"),shell,"busy");const id=await StartLocal(shell);registerSession(id,shell==="cmd"?"CMD":"PowerShell",shell,null);}
 catch(e){showError(t("localFailure"),e);}
}

async function runAction(a) {

  if (a === "settings") openSettingsDlg();
  if(a==="settings-save"){try{await saveSettingsFromDialog();}catch(e){const err=document.getElementById("settingsError");err.textContent=String(e);err.classList.remove("hidden");}}
  if (a === "settings-cancel") document.getElementById("dlgSettings").close();
  if(a==="reconnect-auth-submit")await submitReconnectAuth();
  if(a==="reconnect-auth-cancel"){clearReconnectAuth();document.getElementById("dlgReconnectAuth").close();}
  if(a==="ssh-question-use")await respondSSHQuestion(true,false);
  if(a==="ssh-question-answer")await respondSSHQuestion(false,false);
  if(a==="ssh-question-cancel")await respondSSHQuestion(false,true);
  if (a === "pick-log-dir") {
    const dir = await PickLogFolder();
    if (dir) document.getElementById("setLogDir").value = dir;
  }
  if (a === "about") {
    const info = await GetAppInfo();
    document.getElementById("aboutVersion").textContent = `v${info.version}`;
    document.getElementById("aboutCopyright").textContent = info.copyright;
    const link = document.getElementById("aboutRepository");
    link.textContent = info.repositoryURL;
    link.href = info.repositoryURL;
    document.getElementById("dlgAbout").showModal();
  }
  if (a === "about-repository") await OpenProjectRepository();
  if (a === "about-licenses") {
    document.getElementById("licenseText").textContent = await GetLicenseNotices();
    document.getElementById("dlgLicenses").showModal();
    document.getElementById("licenseText").scrollTop = 0;
  }
  if (a === "licenses-close") document.getElementById("dlgLicenses").close();
  if (a === "about-close") document.getElementById("dlgAbout").close();
  if(a==="add-folder")createFolder();
  if(a==="connect-selected"&&state.selectedProfile)await connectProfile(state.selectedProfile);
  if(a==="server-more"){
    const rect=document.querySelector('[data-action="server-more"]').getBoundingClientRect();
    showCtx(rect.right-180,rect.bottom,[{label:t("import"),run:()=>openImportDlg()},{label:t("export"),run:()=>ExportConnectionsDialog()}]);
  }
  if(a==="connection-retry"&&state.activeAttempt){
    const job=state.attempts.get(state.activeAttempt);if(!job||job.phase==="busy")return;
    if(job.phase==="auth"){
      const secret=document.getElementById("authSecret").value;if(!secret){document.getElementById("authSecret").focus();return;}
      await connectProfile(job.id,{secret,remember:document.getElementById("authRemember").checked});
    }else await connectProfile(job.id);
  }
  if(a==="connection-edit"&&state.activeAttempt){const profile=state.profiles.find(p=>p.id===state.activeAttempt);if(profile)openServerEditor(profile);else showError(t("failure"),t("profileFailure"));}
  if(a==="connection-close"&&state.activeAttempt)removeAttempt(state.activeAttempt);
  if(a==="close-tab"){if(state.activeSession)requestCloseSession(state.activeSession);else if(state.activeAttempt)removeAttempt(state.activeAttempt);}
  if(a==="error-close")document.getElementById("dlgError").close();

  if (a === "add-server") openServerEditor(null);
  if (a === "server-save") await saveServer();
  if (a === "test-server") await testServer();
  if (a === "server-cancel") document.getElementById("dlgServer").close();
  if (a === "pick-key") {
    const path = await PickKeyFile();
    if (path) {document.getElementById("srvKey").value = path;toggleAuthRows();}
  }
  if (a === "import") openImportDlg();
  if (a === "import-pick") await pickAndImport();
  if (a === "import-cancel") document.getElementById("dlgImport").close();
  if (a === "import-dup-skip") await importDupResolve("skip");
  if (a === "import-dup-add") await importDupResolve("add");
  if (a === "import-dup-overwrite") await importDupResolve("overwrite");
  if (a === "import-dup-cancel") { state.importJob = null; document.getElementById("dlgImportDup").close(); }
  if (a === "export") await ExportConnectionsDialog();
  if (a === "prompt-ok") {
    document.getElementById("dlgPrompt").close();
    const cb=state.promptCb;await cb?.(document.getElementById("dlgPromptValue").value);
    state.promptCb = null;
  }
  if (a === "prompt-cancel") { document.getElementById("dlgPrompt").close(); state.promptCb = null; }
  if(a==="session-close-confirm"||a==="session-close-cancel")respondSessionClose(a==="session-close-confirm");
  if(a==="exit-confirm"||a==="exit-cancel")await respondExitDialog(a==="exit-confirm");
  if (a === "confirm-yes") {
    document.getElementById("dlgConfirm").close();
    const cb=state.confirmCb;state.confirmCb=null;state.confirmCancelCb=null;await cb?.();
  }
  if (a === "confirm-no") { document.getElementById("dlgConfirm").close(); const cb=state.confirmCancelCb;state.confirmCb=null;state.confirmCancelCb=null;cb?.(); }
  if (a === "toggle-sidebar"||a==="panel-toggle-menu") {
    const c = !document.getElementById("sidebar").classList.contains("collapsed");
    await persistPanel(c, null);
  }
  if (a === "panel-left") await persistPanel(null, "left");
  if (a === "panel-right") await persistPanel(null, "right");
  if(a==="reconnect"&&state.activeSession)await restartSession(state.activeSession);

  if(a==="local-ps")await startLocalShell("powershell");
  if(a==="local-cmd")await startLocalShell("cmd");
  if(a==="sftp-transfer-dismiss"&&!state.folderTransfer?.running){state.folderTransfer=null;renderFolderTransfer();}
  if(a==="sftp-refresh")await renderSftp();
  if(a==="sftp-up")navigateSftpParent();
  if(a==="sftp-upload-folder"){
    const c=sftpContext();if(!c||state.folderTransfer?.running)return;
    const destination=c.data.path,sources=await pickSftpPath(PickOpenFolders);
    if(sources?.length){requireSftp(c.id);await runTransfer(c.id,"upload",sources,destination);}
  }
  if(a==="sftp-upload"){
    const c=sftpContext();if(!c||state.folderTransfer?.running)return;
    const destination=c.data.path,sources=await pickSftpPath(PickOpenFiles);
    if(sources?.length){requireSftp(c.id);await runTransfer(c.id,"upload",sources,destination);}
  }
  if(a==="sftp-download-sel"){const c=sftpContext();if(c&&!state.folderTransfer?.running)await sftpDownload(c.id,selectedRemote(c));}
  if(a==="sftp-delete-sel"){const c=sftpContext();if(c&&!state.folderTransfer?.running)confirmSftpDelete(c.id,selectedRemote(c));}

}

document.addEventListener("click", async (e) => {
  const ctxMenu=document.getElementById("ctxMenu"),wasOpen=!ctxMenu.classList.contains("hidden");
  ctxMenu.classList.add("hidden");
  if(wasOpen)requestSftpFollow();
  if (!e.target.closest(".menu-item")) closeMenus();

  const inMenuDrop = e.target.closest(".menu-drop");
  const btn = e.target.closest("[data-action]");
  if (!btn) return;
  if (btn.dataset.action === "about-repository") e.preventDefault();
  if (inMenuDrop) {
    e.stopPropagation();
    closeMenus();
  }
  if(btn.disabled||(!state.initialized&&btn.dataset.action!=="error-close"))return;try{await runAction(btn.dataset.action);}catch(e){showError(t("error"),e);}
});

document.getElementById("srvAuth").addEventListener("change",()=>toggleAuthRows());
document.getElementById("srvKey").addEventListener("input",()=>toggleAuthRows());
document.querySelectorAll('input[name="importMode"]').forEach((r) => {
  r.addEventListener("change", syncImportDupBlock);
});
for(const id of ["serverSearch","homeSearch"])document.getElementById(id).addEventListener("input",e=>renderServerLists(e.target.value));
document.querySelectorAll(".sftp-sort").forEach(btn=>btn.addEventListener("click",()=>sortSftp(btn.dataset.sort)));
document.getElementById("sftpFollow").addEventListener("change",e=>{
  invalidateSftpFollow();
  state.sftpFollow=e.target.checked;
  // Do not carry unconsumed OSC 7 reports across an off/on cycle.
  for(const session of state.sessions.values())session.oscCwd=null;
  if(state.sftpFollow){for(const data of state.sftpStates.values()){data.followPath=null;data.followUnavailable=false;}requestSftpFollow();}
  renderSftpFollowControl();
});
document.querySelectorAll("dialog").forEach(dialog=>dialog.addEventListener("close",()=>requestSftpFollow()));

document.querySelectorAll(".menu-item > button").forEach((b) => {
  b.addEventListener("click", (e) => {
    const wrap = b.parentElement;
    const open = wrap.classList.contains("open");
    document.querySelectorAll(".menu-item").forEach((m) => m.classList.remove("open"));
    if (!open) wrap.classList.add("open");
    e.stopPropagation();
  });
});

document.querySelectorAll(".settings-tabs button").forEach((b) => {
  b.addEventListener("click", () => switchSettingsTab(b.dataset.stab));
});

document.getElementById("setTermTheme")?.addEventListener("change", refreshPreview);
document.getElementById("setTermBackground")?.addEventListener("change", refreshPreview);
document.getElementById("setTermForeground")?.addEventListener("change", refreshPreview);
for(const id of ["setServerStyle","setServerColors","setServerBold"])document.getElementById(id).addEventListener("change",()=>{syncStyleControls();refreshPreview();});
document.getElementById("dlgConfirm").addEventListener("cancel",()=>{const cb=state.confirmCancelCb;state.confirmCb=null;state.confirmCancelCb=null;cb?.();});
document.getElementById("dlgCloseSession").addEventListener("cancel",e=>{e.preventDefault();respondSessionClose(false);});
document.getElementById("dlgExit").addEventListener("cancel",e=>{e.preventDefault();void respondExitDialog(false).catch(err=>showError(t("error"),err));});
document.getElementById("setLogEnabled").addEventListener("change",e=>{
  if(e.target.checked&&!state.settings.logEnabled){
    confirmDlg(t("logWarning"),()=>{},()=>{e.target.checked=false;});
    document.querySelector('#dlgConfirm [data-action="confirm-no"]').focus();
  }
});
document.getElementById("dlgReconnectAuth").addEventListener("cancel",clearReconnectAuth);
document.getElementById("reconnectSecret").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();void submitReconnectAuth();}});
document.getElementById("dlgSSHQuestion").addEventListener("cancel",e=>{e.preventDefault();void respondSSHQuestion(false,true);});
document.getElementById("sshQuestionAnswer").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();void respondSSHQuestion(false,false);}});
document.getElementById("setFontSize")?.addEventListener("change", refreshPreview);
document.getElementById("setFontFamily")?.addEventListener("change", refreshPreview);

document.querySelectorAll("#sidebar .sidebar-tabs button[data-panel]").forEach(btn=>btn.addEventListener("click",()=>showPanel(btn.dataset.panel)));
const divider=document.getElementById("panelDivider");
divider.addEventListener("pointerdown",e=>{
  if(document.getElementById("sidebar").classList.contains("collapsed"))return;
  divider.setPointerCapture(e.pointerId);
  const move=ev=>{const width=state.settings.panelSide==="left"?ev.clientX:innerWidth-ev.clientX; state.settings.panelWidth=Math.max(220,Math.min(520,width));document.documentElement.style.setProperty("--panel-width",state.settings.panelWidth+"px");};
  const up=()=>{divider.removeEventListener("pointermove",move);divider.removeEventListener("pointerup",up);divider.removeEventListener("pointercancel",up);SaveSettings(state.settings).catch(e=>showError(t("error"),e));};
  divider.addEventListener("pointermove",move);divider.addEventListener("pointerup",up);divider.addEventListener("pointercancel",up);
});
document.getElementById("authSecret").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();document.getElementById("connectionRetry").click();}});

document.getElementById("dlgSettings").addEventListener("close",()=>{disposePreview();});
document.getElementById("dlgPromptValue").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();document.querySelector('[data-action="prompt-ok"]').click();}});
function bindRuntimeEvents(){
EventsOn("app:confirmExit",id=>{void showExitDialog(id).catch(err=>showError(t("error"),err));});
EventsOn("term:output",payload=>{
  if(state.retired.has(payload.id))return;
  const bytes=b64ToBytes(payload.data),s=state.sessions.get(payload.id);
  if(s?.term){s.term.write(bytes);requestSftpFollow(payload.id);}
  else{
    const pending=state.pending.get(payload.id)||[];
    pending.push(bytes);state.pending.set(payload.id,pending);
  }
});
EventsOn("term:closed",p=>markDisconnected(p.id,p.error||""));
EventsOn("term:error",p=>{if(state.retired.has(p.id))return;const sess=state.sessions.get(p.id);if(sess){showSessionWarning(sess,p.error);}else state.pendingWarnings.set(p.id,p.error);});
EventsOn("connection:stage",p=>{const a=state.attempts.get(p.id);if(a?.phase==="busy"){a.key=p.stage;renderAttempt(a);}});
EventsOn("auth:question",q=>{state.sshQuestionQueue.push(q);showNextSSHQuestion();});
EventsOn("auth:questionClosed",q=>closeSSHQuestion(q.id));
EventsOn("sftp:folderProgress",p=>{const job=state.folderTransfer;if(job?.id===p.transferId&&job.sid===p.sessionId){job.progress=p.progress;renderFolderTransfer();}});
EventsOn("session:opened",()=>{});
}
bindTabReordering();
// Dialog buttons form a keyboard navigation cycle. Never intercept arrows in
// input/select/textarea controls (caret, number steppers, radio choices, etc.).
document.addEventListener("keydown",e=>{
  if(e.ctrlKey||e.altKey||e.metaKey||e.shiftKey)return;
  const direction=e.key==="ArrowLeft"||e.key==="ArrowUp"?-1:
    e.key==="ArrowRight"||e.key==="ArrowDown"?1:0;
  if(!direction||!(e.target instanceof Element))return;
  const dialog=e.target.closest("dialog[open]");
  if(!dialog||!(e.target instanceof HTMLButtonElement||e.target===dialog))return;
  const buttons=[...dialog.querySelectorAll("button:not(:disabled)")].filter(button=>
    button.closest("dialog")===dialog&&!button.closest("[hidden],[inert]")&&
    button.getClientRects().length&&getComputedStyle(button).visibility==="visible");
  if(!buttons.length)return;
  const index=buttons.indexOf(e.target);
  const next=buttons[index<0?(direction>0?0:buttons.length-1):
    (index+direction+buttons.length)%buttons.length];
  e.preventDefault();e.stopPropagation();
  next.focus();
},true);
window.addEventListener("keydown",e=>{
  if(!state.initialized||document.querySelector("dialog[open]"))return;
  const hk=state.settings.hotkeys||{};
  // Never steal the ordinary Ctrl+C/V gestures from the shell or form fields.
  const clipboardKey=e.ctrlKey&&!e.altKey&&!e.metaKey&&["KeyC","KeyV"].includes(e.code);
  const legacyMatch=legacyHotkeys.some(name=>matchHotkey(e,hk[name],true));
  if(!clipboardKey&&!legacyMatch&&document.querySelector("#tabbar .tab")){
    const direction=matchHotkey(e,hk.nextTab??"ctrl+tab",true)?1:matchHotkey(e,hk.prevTab??"ctrl+shift+tab",true)?-1:0;
    if(direction){e.preventDefault();e.stopImmediatePropagation();activateRelativeTab(direction);return;}
  }
  if(e.target instanceof Element&&e.target.matches("input,textarea,select")&&!e.target.classList.contains("xterm-helper-textarea"))return;
  const stopped=state.sessions.get(state.activeSession);
  if(stopped&&!stopped.connected&&e.target instanceof Node&&stopped.host.contains(e.target)&&!e.repeat&&!e.ctrlKey&&!e.altKey&&!e.metaKey&&!e.shiftKey){
    const key=e.key.toLowerCase(),physical=e.code;
    if(key==="enter"&&e.target instanceof Element&&e.target.closest(".stop-action"))return;
    const invoke=key==="enter"?()=>requestCloseSession(state.activeSession):key==="r"||physical==="KeyR"?()=>restartSession(state.activeSession):key==="s"||physical==="KeyS"?()=>saveStoppedTerminal(state.activeSession):null;
    if(invoke){e.preventDefault();e.stopPropagation();invoke();return;}
  }
  if(e.target instanceof Element&&e.target.classList.contains("xterm-helper-textarea")&&e.ctrlKey&&!e.shiftKey&&!e.altKey&&!e.metaKey)return;
  if(clipboardKey)return;
  if(matchHotkey(e,hk.search)){e.preventDefault();e.stopPropagation();void focusServers();}
  else if(matchHotkey(e,hk.newConn)){e.preventDefault();e.stopPropagation();openServerEditor(null);}
  else if(matchHotkey(e,hk.reconnect)){e.preventDefault();e.stopPropagation();document.querySelector('[data-action="reconnect"]:not(:disabled)')?.click();}
  else if(matchHotkey(e,hk.closeTab)){e.preventDefault();e.stopPropagation();runAction("close-tab");}
},true);
async function focusServers(){try{if(state.settings.panelCollapsed)await persistPanel(false,null);showPanel("servers");document.getElementById("serverSearch").focus();}catch(e){showError(t("error"),e);}}
state.forceHome=true;
try{await WaitForBridge();await preloadTerminalFonts();bindRuntimeEvents();await loadState(true);bindHotkeys();state.initialized=true;showHome();try{await EnableExitDialog();}catch(e){console.warn(e);}}catch(e){applyI18n();showError(t("startupFailure"),e);document.querySelectorAll("button,input,select").forEach(x=>{if(x.dataset.action!=="error-close")x.disabled=true;});}