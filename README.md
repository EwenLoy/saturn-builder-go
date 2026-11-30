# Saturn Builder

[![CI](https://github.com/EwenLoy/saturn-builder-go/actions/workflows/ci.yml/badge.svg)](https://github.com/EwenLoy/saturn-builder-go/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/EwenLoy/saturn-builder-go?sort=semver)](https://github.com/EwenLoy/saturn-builder-go/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go)](go.mod)

Минимальная программа для сборки Android APK из ZIP-архива **HTML5** или
**Cordova** проекта. Один бинарник, интерфейс на Fyne, никакой собственной
инфраструктуры: сборку выполняет официальный Cordova CLI.

```
ZIP → распаковка → определение HTML5/Cordova → Cordova build android → APK
```

![Главное окно](docs/screenshot-main.png)

Язык интерфейса (русский/английский) переключается в окне настроек — шестерёнка
в шапке; выбор запоминается.

## Готовые сборки

Файлы лежат в [релизах](https://github.com/EwenLoy/saturn-builder-go/releases):
Windows (`saturn-builder-windows-amd64.zip`), Linux
(`saturn-builder-linux-amd64.tar.gz`), macOS (`saturn-builder-darwin-arm64.tar.gz`).

## Что нужно на машине

| Компонент | Требование |
| --- | --- |
| Node.js | 20+ (вместе с npm) |
| JDK | 17+ |
| Android SDK | `platforms/android-*`, `build-tools/*`, `platform-tools` |
| Gradle | 8+ (необязательно: Cordova берёт wrapper) |
| Cordova CLI | ставится программой через npm при первой сборке |

Программа ищет инструменты сама. При первом запуске, если чего-то не хватает,
открывается окно настройки: можно **скачать недостающее автоматически**
(нужен интернет, около 600 МБ) или **указать папку** с уже скачанными
инструментами. Выбранная папка запоминается. Кнопка «Настроить» в шапке
открывает это окно повторно, «Папка зависимостей» в настройках меняет каталог.

- **Node.js** — `%LOCALAPPDATA%\Saturn Builder\dependencies\toolchains\node\*`,
  затем `...\dependencies\node`, затем `node` из `PATH`;
- **Cordova CLI** — кэш `...\dependencies\toolchains\cordova\*`, затем
  `...\dependencies\cordova-cli`, иначе `npm install cordova@13` при сборке;
- **JDK** — `JAVA_HOME`, затем кэш `...\toolchains\jdk\*`, затем
  `...\dependencies\jdk`, затем `java` из `PATH`;
- **Android SDK** — `ANDROID_HOME` / `ANDROID_SDK_ROOT`, затем
  `...\dependencies\android-sdk`, затем `%LOCALAPPDATA%\Android\Sdk`;
- **Gradle** — `...\toolchains\gradle\*` или `...\dependencies\gradle`.

Установщик скачивает Node.js 20, Temurin JDK 17, Android cmdline-tools,
Gradle 8.13 и принимает лицензии SDK, затем ставит `platform-tools`,
`platforms;android-36` и `build-tools;36.0.0`.

Каталог зависимостей можно переопределить переменной `SATURN_DEPS`,
каталог готовых APK — `SATURN_OUTPUT`.

## Выбор файлов и требования Google Play

Архив, keystore и место сохранения журнала выбираются **системным** диалогом
(Windows: «Проводник», Linux/macOS: диалог рабочего стола через `zenity`), а не
окном Fyne. Если системный диалог недоступен, программа сама переходит на
запасной вариант Fyne.

Кнопка с шестернёй в правом верхнем углу открывает **настройки**:

- актуальные требования Google Play — `targetSdk` не ниже 36 (Android 16) для
  новых приложений и обновлений с 31 августа 2026, публикация только `.aab`,
  поддержка 64 бит;
- готовый фрагмент `config.xml` с `android-targetSdkVersion` и команда
  `sdkmanager` для установки платформы и Build-Tools;
- найденные инструменты с версиями: Node.js, npm, Cordova CLI, JDK, Gradle;
- параметры Android SDK: каталог, установленные платформы и Build-Tools.

Рядом с шестернёй — индикатор состояния: зелёный кружок и текст
«Инструменты готовы», если найдено всё; красный кружок и список недостающего,
если чего-то нет.

## Как собрать APK

1. **Перетащите ZIP** в область с пунктирной рамкой или **нажмите** на неё —
   откроется системный диалог (или запустите `"Saturn Builder.exe" C:\app.zip`).
   - HTML5: `index.html` в корне архива (например, экспорт Construct 3).
   - Cordova: `config.xml` в корне архива.
   - Общая папка-обёртка в архиве снимается автоматически.

   До загрузки архива поля приложения скрыты: показана только область
   перетаскивания. После загрузки в ней видно имя файла и полный путь, а
   вместо стрелки появляется зелёная галочка — архив принят. Журнал при
   повторной загрузке очищается, затем пишется «Файл загружен» и данные
   проекта.

   Пока файл несут над окном, рамка области становится синей, а подпись
   просит отпустить файл: окно принимает файлы через COM-приёмник OLE
   (`drop_target_windows.c`), поэтому «призрак» файла рисует системный
   помощник поверх нашего окна, а не окно-источник.
2. Для HTML5 откройте **Настройки приложения** — окно из двух частей: слева
   крупные иконка программы и splash-экран с кнопками загрузки, справа
   компактные поля config.xml: ID, название, версия, код версии, описание,
   автор, email, сайт, минимальная и целевая версии Android, ориентация,
   URL whitelist. Splash передаётся через
   `AndroidWindowSplashScreenAnimatedIcon` — так его подхватывает
   cordova-android 12+. У Cordova-проекта эти данные берутся из его
   config.xml, кнопка настроек отключена.
3. Выберите **тип сборки** в списке:

| Тип сборки | Результат |
| --- | --- |
| Отладочный APK | `app-debug.apk` |
| Неподписанный релиз APK | `app-release-unsigned.apk` |
| Неподписанный AAB | `app-release.aab` |
| Подписанный отладочный APK | debug APK с вашим keystore |
| Подписанный релиз APK | релизный APK с вашим keystore |
| Подписанный AAB | релизный AAB с вашим keystore |

   Для подписанных типов откроется блок «Подпись сборки»: укажите
   `.keystore`/`.jks`, alias и пароли — подпись выполняет Cordova через
   `apksigner`.
4. **Собрать**. Готовый файл копируется в `Downloads\Saturn Builder`.
   Окно «Сборка завершена» устроено сверху вниз: по центру окна крупный
   QR-код поддержки проекта, под ним подпись, затем итог сборки — путь
   целиком и кнопки «Копировать путь» и «Открыть папку».

Кнопка **Отмена** завершает сборку вместе с дочерними процессами
(`node` → `npm` → `gradle`). Окно закрывается сразу, если ничего не выполняется,
и спрашивает подтверждение только во время реальной работы.

## Сборка программы из исходников

Нужен C-компилятор (CGO). Быстрее всего LLVM-MinGW (clang + lld):

```powershell
./scripts/build.ps1
```

Скрипт ищет `clang` в `D:\llvm-mingw`, `C:\llvm-mingw`,
`%LOCALAPPDATA%\llvm-mingw`, затем `gcc` в `PATH` и типовых местах MinGW.

Вручную:

```powershell
$env:CC = "D:\llvm-mingw\llvm-mingw-20261117-ucrt-x86_64\bin\clang.exe"
$env:CXX = "D:\llvm-mingw\llvm-mingw-20261117-ucrt-x86_64\bin\clang++.exe"
$env:CGO_ENABLED = "1"
go build -trimpath -ldflags "-s -w -H=windowsgui" -o "bin\Saturn Builder.exe" .
```

Linux/macOS:

```sh
# Debian/Ubuntu
sudo apt install build-essential libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
./scripts/build.sh
```

На macOS достаточно `xcode-select --install` и того же скрипта.

## Тесты

```sh
go test ./...                 # модульные тесты, без сети
SATURN_E2E=1 go test -run TestBuildSampleZip -v .   # настоящая сборка APK
SATURN_E2E_TYPES=1 go test -run TestBuildAllTypes -v .  # все типы сборки
SATURN_SNAPSHOT=1 go test -run TestSnapshotUI -v .  # снимки интерфейса в .tmp
```

Тесты установщика проверяют распаковку zip/tar.gz, защиту от путей `..`,
файлы лицензий SDK и поиск инструментов в старой раскладке
(`dependencies\node`, `dependencies\jdk`) без обращения к сети.

Снимки окна на рабочем столе (нужен рабочий стол, окно выводится поверх;
курсор мыши скрипт не трогает):

```powershell
./scripts/screenshot.ps1 -Exe "bin\Saturn Builder.exe" -Out bin\shot-main.png
./scripts/screenshot.ps1 -Exe "bin\Saturn Builder.exe" -Out bin\shot-loaded.png -Archive "C:\app.zip"
```

## Структура

```
main.go             интерфейс, поиск инструментов, распаковка, сборка
bootstrap.go        первое окно: автоматическая установка или выбор папки
installer.go        скачивание и распаковка Node.js, JDK, SDK, Gradle
dropzone.go         область перетаскивания ZIP с пунктирной рамкой
drop_cgo_windows.go приём файлов OLE: регистрация и обратные вызовы
drop_target_windows.c  COM-приёмник IDropTarget и помощник «призрака» файла
html5_settings.go   окно настроек приложения: поля config.xml, иконка, splash
dialogs.go          системные диалоги выбора файлов и каталогов (zenity)
settings.go         окно настроек: требования Google Play, версии, Android SDK
ui_util.go          выравнивание по центру, высокие поля, цвета индикатора
assets.go           встроенные логотип и QR-код поддержки
assets/             logo.png (иконка окна), donate.png (QR поддержки)
proc_windows.go     скрытие консольных окон, завершение дерева процессов
proc_unix.go        то же для Linux/macOS
main_test.go        модульные тесты
installer_test.go   распаковка архивов, лицензии, старая раскладка зависимостей
settings_test.go    тесты списков SDK, фильтров и требований Play
dropzone_test.go    тесты области перетаскивания и её пунктира
e2e_test.go         опциональная настоящая сборка по SATURN_E2E=1
e2e_types_test.go   проверка всех типов сборки по SATURN_E2E_TYPES=1
ui_snapshot_test.go снимок интерфейса без открытия окна
scripts/            сборка бинарника и снимки окна
```

## Замечания

- Перетаскивание файлов на Windows обслуживает COM-приёмник из
  `drop_target_windows.c`: Go не может быть вызываемым через таблицу
  виртуальных методов (Windows с защитой потока управления роняет процесс),
  поэтому COM-часть написана на C, а Go получает только уведомления.
- Регистрация приёмника ждёт первый кадр окна: если инициализировать OLE во
  время первого рендера, окно остаётся пустым.
- Пароли хранятся только в памяти, но передаются Cordova аргументами
  командной строки (иначе `cordova build` их не принимает); в журнале они
  заменены на `***`.
- Системный диалог открывается в отдельной горутине, поэтому окно программы не
  замирает, пока пользователь выбирает файл.
- Архив распаковывается с защитой от `..`, абсолютных путей и символических
  ссылок.
- Программа не меняет глобальные переменные среды: всё передаётся дочерним
  процессам через `Env`.

## Непрерывная интеграция

| Файл | Что делает |
| --- | --- |
| `.github/workflows/ci.yml` | `gofmt`, `go vet` и тесты на Linux под Xvfb, затем сборка на всех платформах |
| `.github/workflows/_build.yml` | общая матрица сборки: Windows (MinGW + `windres`), Linux, macOS; кладёт архивы в артефакты |
| `.github/workflows/release.yml` | по тегу `v*` собирает всё заново и публикует релиз с файлами |

Выпуск новой версии:

```sh
git tag v1.0.1
git push origin v1.0.1
```

## Скриншоты

| Главное окно | Настройки |
| --- | --- |
| ![Главное окно](docs/screenshot-main.png) | ![Настройки](docs/screenshot-settings.png) |

![Настройки приложения](docs/screenshot-app-settings.png)

## Лицензия

MIT — см. [LICENSE](LICENSE).
