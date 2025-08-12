package appcontext

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Galdoba/ffscan/internal/config"
	"github.com/Galdoba/ffscan/internal/declare"
	"github.com/Galdoba/ffscan/internal/logger"
	"github.com/Galdoba/golog"
	"github.com/Galdoba/xdgpaths"
)

type AppContext struct {
	Cfg     *config.Config
	Log     *golog.Logger
	ErrInit error
}

func InitAppContext() *AppContext {
	ac := AppContext{}
	paths := xdgpaths.New(declare.APP_NAME)
	vitalPaths := []string{paths.ConfigFile(), paths.LogFile()}
	for _, path := range vitalPaths {
		_, err := os.Open(path)
		switch err {
		case nil:
		default:
			if errors.Is(err, os.ErrNotExist) {
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					ac.ErrInit = err
					return &ac
				}
				f, errC := os.Create(path)
				if errC != nil {
					ac.ErrInit = errC
					return &ac
				}
				defer f.Close()
			} else {

			}
		}
	}
	ac.Cfg, ac.ErrInit = config.Load()
	if ac.ErrInit != nil {
		return &ac
	}
	ac.Log = logger.New(ac.Cfg)
	return &ac
}
