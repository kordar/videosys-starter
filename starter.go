package videosys_starter

import (
	"log/slog"
	"os"
	"strings"

	goframeworkvideosys "github.com/kordar/goframework-videosys"
	videocollection "github.com/kordar/video-collection"
	"github.com/spf13/cast"
)

type Load func(moduleName string, itemId string, configuration videocollection.Configuration, retry videocollection.Retry, item map[string]string)

type StreamModule struct {
	name string
	load Load
}

func NewStreamModule(name string, load Load) *StreamModule {
	return &StreamModule{name, load}
}

func (m StreamModule) Name() string {
	return m.name
}

func (m StreamModule) _load(id string, cfg map[string]string) {
	if id == "" {
		slog.Error("the attribute id cannot be empty", "module", m.Name())
		os.Exit(1)
	}

	if m.load == nil {
		slog.Error("the load function is required", "module", m.Name())
		os.Exit(1)
	}

	configuration := videocollection.Configuration{
		Input:              videocollection.Input(cast.ToInt(cfg["input"])),
		Output:             videocollection.Output(cast.ToInt(cfg["output"])),
		OutputType:         videocollection.OutputFormat(cast.ToInt(cfg["output_type"])),
		FFmpegInputPath:    cfg["ffmpeg_input_path"],
		FFmpegOutputPath:   cfg["ffmpeg_output_path"],
		FFmpegPipeBuffSize: cast.ToInt(cfg["ffmpeg_pipe_buff_size"]),
	}

	if cfg["name"] != "" {
		configuration.Name = cfg["name"]
	} else {
		configuration.Name = id
	}

	if cfg["ffmpeg_raw_input_args"] != "" {
		configuration.FFmpegRawInputArgs = strings.Split(cfg["ffmpeg_raw_input_args"], " ")
	}

	if cfg["ffmpeg_raw_output_args"] != "" {
		configuration.FFmpegRawOutputArgs = strings.Split(cfg["ffmpeg_raw_output_args"], " ")
	}

	retry := retryHandle(cfg)
	m.load(m.name, id, configuration, retry, cfg)

	go func() {
		if err := goframeworkvideosys.Start(id); err == nil {
			slog.Info("start stream successfully", "module", m.Name(), "id", id)
		} else {
			slog.Warn("start stream failed", "module", m.Name(), "id", id, "err", err)
		}
	}()

	slog.Info("loading module finished", "module", m.Name(), "id", id)
}

func (m StreamModule) Load(value interface{}) {

	items := cast.ToStringMap(value)
	if items["id"] != nil {
		id := cast.ToString(items["id"])
		m._load(id, cast.ToStringMapString(value))
		return
	}

	for key, item := range items {
		m._load(key, cast.ToStringMapString(item))
	}

}

func (m StreamModule) Close() {
}
