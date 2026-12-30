# NephilTerm

[Русский](#русский) · [English (US)](#english-us)

## Русский

NephilTerm — компактный SSH-клиент для Windows x64. Терминал, файловый менеджер SFTP и локальные оболочки в одном окне. Создан для повседневной работы с серверами. [Репозиторий проекта](https://github.com/Hyacinth55/NephilTerm).

### Возможности

- SSH: вход по паролю и ключу (OpenSSH, PuTTY PPK v2/v3), KeepAlive и переподключение.
- Вкладки с перетаскиванием, переключение Ctrl+Tab / Ctrl+Shift+Tab, группы сохранённых серверов и поиск.
- SFTP: загрузка и скачивание файлов и каталогов, навигация, сортировка, переименование, удаление и изменение прав доступа. При замене файлов на сервере сохраняются права Unix, владелец и группа; если это невозможно, файл не заменяется.
- Локальные PowerShell и CMD.
- Настраиваемые цвета и шрифты терминала, горячие клавиши, копирование и вставка.
- Импорт подключений из NephilTerm JSON, PuTTY (`.reg`) и MobaXterm (`.ini`, `.mxtsessions`); экспорт в JSON без паролей и путей к ключам.
- Русский и английский интерфейс, светлая и тёмная темы.

### Начало работы

1. Распакуйте архив и запустите `NephilTerm.exe`. Установка не обязательна.
2. Добавьте сервер в боковой панели или импортируйте список подключений.
3. Откройте подключение двойным щелчком по серверу. Для работы с файлами выберите вкладку SFTP.

Файлы и каталоги для загрузки выбираются отдельно в стандартных окнах Windows (можно выбрать несколько объектов). Галочка «Следовать за терминалом» в SFTP по умолчанию выключена. При включении SFTP следует за рабочим каталогом основной SSH-оболочки на Linux/OpenSSH либо за каталогом, который оболочка сообщает через OSC 7 для того же хоста. Если каталог недоступен, текущая папка SFTP сохраняется. Вложенные SSH-соединения и оболочки могут не поддерживать слежение.

Правая кнопка мыши вставляет текст из буфера обмена в терминал. В текстовых полях она открывает стандартное контекстное меню редактирования.

**Требования:** Windows x64, Microsoft Edge WebView2 Runtime. Для локальных оболочек требуется Windows 10 версии 1809 или новее.

### Шрифты терминала

DejaVu Sans Mono встроен в программу и не требует отдельной установки. Также поддерживаются следующие десять моноширинных шрифтов:

Cascadia Mono, Cascadia Code, Consolas, Lucida Console, Courier New, JetBrains Mono, Fira Code, Source Code Pro, IBM Plex Mono, Ubuntu Mono.

В настройках терминала отображаются только доступные шрифты. Если нужного шрифта нет в списке, его можно установить в Windows отдельно, после чего перезапустить NephilTerm.

### Безопасность и данные

- Сохранённые пароли защищены средствами Windows DPAPI.
- При первом SSH-подключении проверьте отпечаток ключа сервера. Изменённый ключ отклоняется.
- Запись журналов по умолчанию отключена. При включении видимый вывод терминала сохраняется в открытом виде и может содержать конфиденциальную информацию.

Настройки, подключения, доверенные ключи и зашифрованные пароли хранятся в `%AppData%\NephilTerm\`. Журналы по умолчанию размещаются в папке `logs` рядом с EXE, а при установке в Program Files — в AppData.

### Сборка из исходников

Понадобятся Windows x64, Go 1.26 или новее и Wails CLI v2.17.5. Node.js, npm и Visual Studio не требуются.

Из корня репозитория:

```powershell
.\build.cmd
```

Результат: `dist\NephilTerm.exe` и файлы лицензий. При наличии Inno Setup 6 скрипт также создаёт установщик. При распространении портативной версии сохраняйте оба файла лицензий рядом с EXE.

Локальные тесты:

```powershell
go test ./...
```

### Лицензия

Copyright (c) 2026 Hyacinth55. Собственный код проекта распространяется по [лицензии MIT](LICENSE). Условия распространения сторонних компонентов приведены в [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt). Оба текста также доступны в «О программе».

## English (US)

NephilTerm is a compact SSH client for Windows x64. It combines a terminal, an SFTP file manager, and local shells in a single window, designed for everyday server administration. [Project repository](https://github.com/Hyacinth55/NephilTerm).

### Features

- SSH: password and key authentication (OpenSSH, PuTTY PPK v2/v3), keepalives, and reconnection.
- Reorderable tabs, Ctrl+Tab / Ctrl+Shift+Tab navigation, saved server groups, and search.
- SFTP: upload and download files and folders, browse and sort, rename, delete, and change permissions. Replacing files on the server preserves their Unix permissions, owner, and group; if that is not possible, the original file is not replaced.
- Local PowerShell and CMD shells.
- Customizable terminal colors and fonts, keyboard shortcuts, copy, and paste.
- Import connections from NephilTerm JSON, PuTTY (`.reg`), and MobaXterm (`.ini`, `.mxtsessions`); export to JSON without passwords or key paths.
- Russian and English interfaces, light and dark themes.

### Getting started

1. Extract the archive and run `NephilTerm.exe`. Installation is optional.
2. Add a server in the sidebar or import a list of connections.
3. Double-click a server to connect. Open the SFTP tab to manage files.

Choose files and folders to upload separately in standard Windows dialogs; both support multiple selections. The SFTP “Follow terminal” checkbox is off by default. When enabled, SFTP follows the working directory of the primary SSH shell on Linux/OpenSSH, or a directory reported by the shell via OSC 7 for the same host. If the directory is unavailable, the current SFTP folder is retained. Nested SSH sessions and shells may not support following.

Right-click pastes clipboard text in the terminal. In text fields it opens the standard editing context menu.

**Requirements:** Windows x64 and Microsoft Edge WebView2 Runtime. Local shells require Windows 10 version 1809 or later.

### Terminal fonts

DejaVu Sans Mono is built into the application and does not require separate installation. The following ten monospaced fonts are also supported:

Cascadia Mono, Cascadia Code, Consolas, Lucida Console, Courier New, JetBrains Mono, Fira Code, Source Code Pro, IBM Plex Mono, Ubuntu Mono.

Only available fonts appear in the terminal settings. If a desired font is missing from the list, you can install it separately in Windows and then restart NephilTerm.

### Security and data

- Saved passwords are protected by Windows DPAPI.
- Verify the server's host key fingerprint on the first SSH connection. Changed host keys are rejected.
- Session logging is disabled by default. When enabled, visible terminal output is saved as plain text and may contain sensitive information.

Settings, connections, trusted host keys, and encrypted passwords are stored in `%AppData%\NephilTerm\`. Logs are stored in the `logs` folder next to the executable by default, or in AppData when installed under Program Files.

### Building from source

You need Windows x64, Go 1.26 or later, and Wails CLI v2.17.5. Node.js, npm, and Visual Studio are not required.

From the repository root:

```powershell
.\build.cmd
```

Output: `dist\NephilTerm.exe` and the license files. If Inno Setup 6 is installed, the script also builds an installer. Keep both license files with the executable when distributing the portable version.

Local tests:

```powershell
go test ./...
```

### License

Copyright (c) 2026 Hyacinth55. The project’s own code is released under the [MIT License](LICENSE). Third-party licenses are listed in [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt). Both texts are also available in the About dialog.
