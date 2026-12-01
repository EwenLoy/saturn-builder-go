<div align="center">

<img src="app/assets/logo.png" width="120" alt="Saturn Builder">

# Saturn Builder

**ZIP с HTML5 или Cordova проектом → готовый APK.** Без Android Studio.

[![CI](https://github.com/EwenLoy/saturn-builder-go/actions/workflows/ci.yml/badge.svg)](https://github.com/EwenLoy/saturn-builder-go/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/EwenLoy/saturn-builder-go?sort=semver)](https://github.com/EwenLoy/saturn-builder-go/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

</div>

## Что это

Saturn Builder собирает Android-приложение из обычного ZIP-архива с сайтом
(HTML5) или Cordova-проектом. На Windows сама скачивает всё нужное для сборки.

## Что умеет

| | |
| --- | --- |
| 📦 **ZIP → APK/AAB** | Отладочные, релизные и подписанные сборки |
| 🧰 **Ставит всё сам** | Node.js, JDK 17, Android SDK, Gradle, Cordova CLI (Windows и Linux) |
| 🌍 **Два языка** | Русский и английский, переключаются в настройках |
| 🖼 **Иконка и splash** | Свои картинки, ориентация экрана, ID приложения |
| 📜 **Журнал** | Видно каждый шаг сборки, можно сохранить в файл |
| ⏹ **Отмена** | Останавливает сборку вместе с дочерними процессами |

## Как запустить

1. Скачайте готовый файл со [страницы релизов](https://github.com/EwenLoy/saturn-builder-go/releases):
   `saturn-builder-windows-amd64.exe`, `saturn-builder-linux-amd64`
   или пакет `saturn-builder-linux-amd64.deb`. Архивов нет — распаковывать нечего.
2. Запустите `saturn-builder-windows-amd64.exe` / `saturn-builder-linux-amd64`
   (на Linux сначала `chmod +x`).
3. Перетащите ZIP проекта в окно, выберите тип сборки и нажмите **Собрать**.

На Debian/Ubuntu/Mint проще пакетом — зависимости поставятся сами:

```sh
sudo apt install ./saturn-builder-linux-amd64.deb
saturn-builder
```

Готовый файл появится в `Downloads\Saturn Builder` (Windows) или
`~/Downloads/Saturn Builder` (Linux).

> Папки и имена файлов проекта лучше держать латиницей: Gradle и Cordova
> плохо переносят кириллицу в путях.

## Структура

| Папка | Что внутри |
| --- | --- |
| `app/` | точка входа и интерфейс: главное окно, настройки, диалоги, иконки, встроенные ресурсы |
| `gui/` | переиспользуемые виджеты и раскладки Fyne |
| `runtime/` | подготовка проекта, распаковка архивов, запуск Cordova и копирование APK |
| `dependencies/` | поиск и автоустановка Node.js, JDK, Android SDK, Gradle и Cordova |
| `lang/` | переводы интерфейса (`en.json`) |
| `scripts/` | сборка без CI |

## Linux (Mint / Ubuntu)

Сборка из исходников:
```sh
sudo apt install build-essential libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev zenity
git clone https://github.com/EwenLoy/saturn-builder-go
cd saturn-builder-go
./scripts/build.sh
./bin/saturn
```

Без `.deb` готовому бинарнику нужны библиотеки:
`sudo apt install libgl1 libx11-6 libxrandr2 libxcursor1 libxi6 libxinerama1 libxkbcommon0 libwayland-client0 zenity`.
Пакет `.deb` тянет их сам.

Для настоящей сборки APK нужны инструменты. Node.js 20+ удобнее через
[nvm](https://github.com/nvm-sh/nvm), JDK и Android SDK — пакетами:

```sh
sudo apt install openjdk-17-jdk
export JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64

export ANDROID_HOME="$HOME/Android/Sdk"
yes | "$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager" --licenses
"$ANDROID_HOME/cmdline-tools/latest/bin/sdkmanager" \
  "platform-tools" "platforms;android-36" "build-tools;36.0.0"
```

Программа ищет инструменты в `PATH`, `JAVA_HOME`, `ANDROID_HOME` /
`ANDROID_SDK_ROOT`, затем в своей папке зависимостей. Автоустановка работает
на Windows и Linux (x86-64): на Linux инструменты кладутся в
`~/.cache/saturn-builder/dependencies`. Свою папку можно задать в настройках
(«Папка зависимостей») или переменной `SATURN_DEPS`. Cordova CLI программа
поставит сама через npm при первой сборке.

Проверка: откройте окно настроек (шестерёнка) — там видно, что найдено, а что нет.
Для быстрого теста подойдёт архив из одного файла:

```sh
mkdir -p /tmp/demo && echo '<h1>Hello</h1>' > /tmp/demo/index.html
(cd /tmp/demo && zip -r ~/demo.zip .)
```

## Windows — сборка из исходников

Нужен Go 1.26+ и C-компилятор (CGO): LLVM-MinGW или MinGW-w64.

```powershell
./scripts/build.ps1          # bin\Saturn Builder.exe
```

Релиз собирается сам по тегу:

```sh
git tag v1.0.1 && git push origin v1.0.1
```

## Лицензия

MIT — см. [LICENSE](LICENSE).
