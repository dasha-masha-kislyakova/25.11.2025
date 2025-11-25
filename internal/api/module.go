package api
import "go.uber.org/fx"
var Module = fx.Options(
    fx.Provide(NewMux),
    fx.Invoke(RegisterHandlers),
    fx.Invoke(StartHTTPServer),
)
