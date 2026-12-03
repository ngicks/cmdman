package store

import "github.com/ngicks/cmdman/cmdmanlib/cmdman/model"

// ConfigFileName is the fixed name of the per-command configuration file.
const ConfigFileName = "config.json"

const (
	AnnotationAutoRemove = model.AnnotationAutoRemove
)

const DefaultScrollbackBytes = 1048576 // 1 MiB
