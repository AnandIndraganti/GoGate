package server

import (
	"reverseProxy/internal/configs"
	"reverseProxy/internal/logger"
	"sync/atomic"

	"github.com/fsnotify/fsnotify"
)

var routerHolder atomic.Value

func watchConfig(path string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		logger.L.Fatalf("fsnotify: %v", err)
	}
	defer watcher.Close()
	err = watcher.Add(path)
	if err != nil {
		logger.L.Fatalf("watcher add: %v", err)
	}
	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				logger.L.Infof("fsnotify: event channel closed")
				return
			}
			if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Rename) != 0 {
				logger.L.Infof("[reload] change detected: %s", event.Name)
				tryReload()
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				logger.L.Infof("fsnotify: error channel closed")
				return
			}
			logger.L.Infof("fsnotify: error: %v", err)
			return
		}
	}
}

func tryReload() {
	config, err := configs.LoadConfiguration()
	if err != nil {
		logger.L.Infof("[reload] invalid config: %v (keeping old)", err)
		return
	}
	newRouter, err := BuildRouter(config)
	if err != nil {
		logger.L.Infof("[reload] build router: %v (keeping old)", err)
		return
	}
	routerHolder.Store(newRouter)
	logger.L.Infof("[reload] configuration reloaded successfully")
}
