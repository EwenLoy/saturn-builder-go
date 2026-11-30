package main

// Английские переводы для области перетаскивания ZIP (dropzone.go).
// Ключи — ровно исходные русские строки из кода.
func init() {
	addEN(map[string]string{
		dropPromptTitle:    "Drag a ZIP here or click to choose",
		dropPromptSubtitle: "HTML5 archive (index.html) or Cordova (config.xml)",
		dropActiveTitle:    "Drop the file to load the archive",
		dropActiveSubtitle: "Only .zip files are supported",
	})
}
