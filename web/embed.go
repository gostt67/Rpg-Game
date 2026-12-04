// Пакет web вшивает статические файлы интерфейса прямо в исполняемый файл,
// поэтому для запуска достаточно одного бинарника.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var files embed.FS

// Static возвращает содержимое папки static как файловую систему.
func Static() (fs.FS, error) { return fs.Sub(files, "static") }
