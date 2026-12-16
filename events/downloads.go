package events

type DownloadCompleted struct {
	DownloadID int64
}

type DownloadFailed struct {
	DownloadID int64
	Error      string
}
