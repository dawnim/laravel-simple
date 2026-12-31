package resources

import (
	_ "embed"
	"encoding/json"
	"html/template"
)

// 首屏和客户端共用同一份配色和插图。

//go:embed js/palettes.json
var Palettes json.RawMessage

//go:embed js/images/intro.svg
var Intro template.HTML

//go:embed js/images/bay.svg
var Bay template.HTML
