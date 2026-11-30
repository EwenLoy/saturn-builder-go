<div align="center">

<img src="assets/logo.png" width="120" alt="Saturn Builder">

# Saturn Builder

**ZIP с HTML5 или Cordova проектом → готовый APK.** Без Android Studio.

[![CI](https://github.com/EwenLoy/saturn-builder-go/actions/workflows/ci.yml/badge.svg)](https://github.com/EwenLoy/saturn-builder-go/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/EwenLoy/saturn-builder-go?sort=semver)](https://github.com/EwenLoy/saturn-builder-go/releases)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%2F11-blue)](https://github.com/EwenLoy/saturn-builder-go/releases)

</div>

![Главное окно](docs/screenshot-main.png)

## Что это

Saturn Builder — маленькая программа для Windows, которая собирает Android-приложение
из обычного ZIP-архива с сайтом (HTML5) или Cordova-проектом. Всё, что нужно для
сборки, она скачивает и устанавливает сама.

## Что умеет

| | |
| --- | --- |
| 📦 **ZIP → APK/AAB** | Отладочные, релизные и подписанные сборки |
| 🧰 **Ставит всё сам** | Node.js, JDK 17, Android SDK, Gradle, Cordova CLI |
| 🌍 **Два языка** | Русский и английский, переключаются в настройках |
| 🖼 **Иконка и splash** | Свои картинки, ориентация экрана, ID приложения |
| 📜 **Журнал** | Видно каждый шаг сборки, можно сохранить в файл |
| ⏹ **Отмена** | Останавливает сборку вместе с дочерними процессами |

## Как начать

1. Скачайте `saturn-builder-windows-amd64.zip` со [страницы релизов](https://github.com/EwenLoy/saturn-builder-go/releases).
2. Распакуйте и запустите `Saturn Builder.exe`.
3. При первом запуске программа предложит скачать зависимости (~600 МБ) —
   или укажите папку, где они уже лежат.
4. Перетащите ZIP проекта в окно, выберите тип сборки и нажмите **Собрать**.

Готовый файл появится в `Downloads\Saturn Builder`.

> Папки и имена файлов проекта лучше держать латиницей: Gradle и Cordova
> плохо переносят кириллицу в путях.

## Что использует

Node.js 20+, JDK 17+, Android SDK (platform 36, build-tools 36), Gradle, Cordova CLI.
Программа ищет их в своих папках, в `PATH`, в `JAVA_HOME` / `ANDROID_HOME`, а при
нехватке ставит сама.

## Сборка из исходников

Нужен Go 1.26+ и C-компилятор (CGO).

```powershell
./scripts/build.ps1          # Windows: bin\Saturn Builder.exe
```

Linux / macOS:

```sh
sudo apt install build-essential libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev  # Debian/Ubuntu
./scripts/build.sh           # bin/saturn
```

Проверки: `go vet ./...`, `go test ./...`. Снимки интерфейса:
`SATURN_SNAPSHOT=1 go test -run TestSnapshotUI .`

Релиз собирается сам по тегу:

```sh
git tag v1.0.1 && git push origin v1.0.1
```

## Лицензия

MIT — см. [LICENSE](LICENSE).
