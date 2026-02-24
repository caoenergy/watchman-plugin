package plugin

type Handler interface {
	Name() string

	Init() error

	Handle(eventType, dir, filename string, isDir bool)

	Close() error
}

const PluginSymbolName = "Plugin"
