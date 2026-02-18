package plugin

type Handler interface {
	// 唯一标识符
	Name() string

	// 插件加载后,调用该方法检查是否真正可用,不可用则丢弃
	Init() error

	// 事件处理
	Handle(eventType, dir, filename string, isDir bool)

	Close() error
}

const PluginSymbolName = "Plugin"
