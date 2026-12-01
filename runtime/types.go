package runtime

// Meta — данные приложения, которые попадают в config.xml и имя готового файла.
type Meta struct {
	ID          string
	Name        string
	Version     string
	Code        int
	Description string
	Author      string
	Email       string
	Website     string
	MinSDK      int
	TargetSDK   int
	Orientation string
	Whitelist   string
	IconPath    string
	SplashPath  string
	Cordova     bool
	// Root — каталог распакованного проекта.
	Root string
}

// BuildType — один пункт списка типов сборки.
type BuildType struct {
	Key     string // суффикс имени файла
	Title   string // пункт списка
	Release bool
	Bundle  bool
	Signed  bool
}

// BuildTypes повторяет список Python-версии.
var BuildTypes = []BuildType{
	{Key: "debug", Title: "Отладочный APK", Release: false, Bundle: false, Signed: false},
	{Key: "release-unsigned", Title: "Неподписанный релиз APK", Release: true, Bundle: false, Signed: false},
	{Key: "aab-unsigned", Title: "Неподписанный AAB", Release: true, Bundle: true, Signed: false},
	{Key: "debug-signed", Title: "Подписанный отладочный APK", Release: false, Bundle: false, Signed: true},
	{Key: "release-signed", Title: "Подписанный релиз APK", Release: true, Bundle: false, Signed: true},
	{Key: "aab-signed", Title: "Подписанный AAB", Release: true, Bundle: true, Signed: true},
}

// PackageType возвращает значение --packageType для Cordova.
func (bt BuildType) PackageType() string {
	if bt.Bundle {
		return "bundle"
	}
	return "apk"
}

// Extension возвращает расширение готового файла.
func (bt BuildType) Extension() string {
	if bt.Bundle {
		return ".aab"
	}
	return ".apk"
}

// BuildRequest — всё, что нужно сборке: проект, данные приложения и подпись.
type BuildRequest struct {
	Type         BuildType
	ProjectRoot  string
	Meta         Meta
	KeystorePath string
	Alias        string
	StorePass    string
	KeyPass      string
}
