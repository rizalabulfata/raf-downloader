package jobs

var All = []any{
	ProcessDownload{},
	FailStuckDownloads{},
	CleanupExpiredDownloads{},
	DeliverTelegramDownload{},
}
