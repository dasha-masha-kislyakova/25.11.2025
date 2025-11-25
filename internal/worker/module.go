package worker
import "go.uber.org/fx"
var Module = fx.Options(
    fx.Provide(NewQueue),
    fx.Invoke(StartWorker),
)
