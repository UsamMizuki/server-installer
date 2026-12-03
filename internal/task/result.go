package task

import "time"

type State string

const (
	Waiting    State = "等待中"
	Connecting State = "连接中"
	Uploading  State = "上传中"
	Running    State = "执行中"
	Success    State = "成功"
	Failed     State = "失败"
	Canceled   State = "已取消"
)

type Result struct {
	LogPath                                    string
	LogBytes                                   int64
	Uploads                                    []UploadProgress
	Address                                    string
	State                                      State
	Start, End                                 time.Time
	ExitCode                                   int
	Error, Log                                 string
	File                                       string
	FileDone, FileTotal, Uploaded, UploadTotal int64
}
type UploadProgress struct {
	Name        string
	Done, Total int64
	Complete    bool
}

func (r Result) Terminal() bool {
	return r.State == Success || r.State == Failed || r.State == Canceled
}

type Record struct {
	TemplateID       int64
	ID, Name, Script string
	Files            []string
	Start, End       time.Time
	Results          []Result
}
