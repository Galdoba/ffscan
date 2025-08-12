package scanner

import (
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/Galdoba/ffscan/internal/appcontext"
	"github.com/Galdoba/ffstuff/pkg/ump"
)

type ScanData struct {
	Name          string
	Duration      float64
	Width         int
	Height        int
	StreamIndexes []string
	FPS           float64
	Languages     []string
	Channels      []int
	ScanError     error
}

func Scan(actx *appcontext.AppContext, args ...string) []ScanData {
	log := actx.Log
	scanData := []ScanData{}
	for i, arg := range args {
		log.Debugf("scan: %v", arg)
		mp := ump.NewProfile()
		sd := ScanData{}
		if err := mp.ConsumeFile(arg); err != nil {
			log.Warnf("scan error: %v", err.Error())
			sd.ScanError = err
		}
		sd.Name = filepath.Base(args[i])
		for s, stream := range mp.Streams {
			switch stream.Codec_type {
			case "video":
				sd.Duration = duration(stream.Duration)
				sd.FPS = fps(stream.Avg_frame_rate)
				sd.StreamIndexes = append(sd.StreamIndexes, fmt.Sprintf("%d:v:%d", i, s))
				sd.Width = stream.Width
				sd.Height = stream.Height
			case "audio":
				sd.StreamIndexes = append(sd.StreamIndexes, fmt.Sprintf("%d:a:%d", i, s))
				sd.Languages = append(sd.Languages, stream.Tags["language"])
				sd.Channels = append(sd.Channels, stream.Channels)
				sd.Channels = append(sd.Channels, stream.Channels)
			case "subtitles":
				sd.StreamIndexes = append(sd.StreamIndexes, fmt.Sprintf("%d:s:%d", i, s))
			default:
				sd.StreamIndexes = append(sd.StreamIndexes, fmt.Sprintf("%d:d:%d", i, s))
			}
		}
		scanData = append(scanData, sd)
	}
	return scanData
}

func duration(s string) float64 {
	fl, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	return fl
}
func fps(s string) float64 {
	switch s {
	case "25/1":
		return 25.0
	}

	return 0.0
}
