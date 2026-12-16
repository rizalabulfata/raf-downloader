package telegram

import "strings"

type ParsedCommand struct {
	Name string
	Arg  string
}

var commandAliases = map[string]string{
	"x":   "download_x_video",
	"tt":  "download_tiktok_video",
	"tts": "download_tiktok_story",
}

func ParseCommand(text string) (ParsedCommand, bool) {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "/") {
		return ParsedCommand{}, false
	}

	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return ParsedCommand{}, false
	}

	rawCmd := strings.TrimPrefix(fields[0], "/")
	if at := strings.Index(rawCmd, "@"); at != -1 {
		rawCmd = rawCmd[:at]
	}

	name := strings.ToLower(strings.ReplaceAll(rawCmd, "-", "_"))
	if name == "" {
		return ParsedCommand{}, false
	}

	if canonical, ok := commandAliases[name]; ok {
		name = canonical
	}

	arg := strings.TrimSpace(strings.TrimPrefix(trimmed, fields[0]))

	return ParsedCommand{
		Name: name,
		Arg:  arg,
	}, true
}
