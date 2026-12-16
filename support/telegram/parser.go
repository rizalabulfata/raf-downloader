package telegram

import "strings"

type ParsedCommand struct {
	Name string
	Arg  string
}

var commandAliases = map[string]string{
	"x":   CmdDownloadXVideo,
	"tt":  CmdDownloadTikTokVideo,
	"tts": CmdDownloadTikTokStory,
	"ig":  CmdDownloadInstagram,
	"yt":  CmdDownloadYouTube,
}

func ParseCommand(text string) (ParsedCommand, bool) {
	return ParseCommandWithMap(text, nil)
}

func ParseCommandWithMap(text string, configured map[string]string) (ParsedCommand, bool) {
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

	if len(configured) > 0 {
		for canonical, customName := range configured {
			if customName == name {
				name = canonical
				break
			}
		}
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
