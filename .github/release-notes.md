<div align="center">
<img width="400" height="249" alt="594954jd6gssdwrn" src="https://github.com/user-attachments/assets/84400f76-8509-49ef-9745-73fc8db63c69" />

### Saturn Builder Go v1.0.0.
</div>


Долго доводил сборку до состояния, когда она работает на чужих машинах, а не только на моей. Главное изменение: приложение теперь смотрит требования конкретного Cordova-проекта и само предлагает поставить нужные компоненты Android SDK. Заодно убрал зависание на скачивании, поправил Gradle и загрузку архивов, когда старый каталог занят.

❤️ [Поддержать развитие проекта](https://dalink.to/ewenloy)

> [!TIP]
> Сборки для Windows и Linux. для Mac OS пока нет, тк не могу тестровать.
>Если что-то падает, присылайте issue с логом, по логу обычно сразу видно, где что упало:)

### Файлы

Архивов больше нет — в релизе лежат готовые файлы:

- `saturn-builder-windows-amd64.exe` — Windows, запускается сразу;
- `saturn-builder-linux-amd64` — Linux, сначала нужен `chmod +x`;
- `saturn-builder-linux-amd64.deb` — Debian/Ubuntu/Mint, ставит зависимости сам.

```sh
chmod +x saturn-builder-linux-amd64
./saturn-builder-linux-amd64
```
