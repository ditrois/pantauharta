package assets

import (
	"crypto/sha256"
	"embed"
	"fmt"
)

//go:embed style.css app.mjs brand.svg social.svg social.png
var Files embed.FS

func Version(name string) string {
	b, _ := Files.ReadFile(name)
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum[:6])
}
func URL(name string) string { return "/assets/" + name + "?v=" + Version(name) }
