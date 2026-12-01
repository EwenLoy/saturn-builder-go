package dependencies

import "github.com/EwenLoy/saturn-builder-go/lang"

// t переводит готовую строку на текущий язык интерфейса.
func t(text string) string { return lang.T(text) }

// tf переводит строку-шаблон и подставляет аргументы.
func tf(format string, args ...any) string { return lang.TF(format, args...) }
