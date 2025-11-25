package app
import (
    "go.uber.org/fx"
    "project/internal/api"
    "project/internal/storage"
    "project/internal/worker"
)
var Module = fx.Options(
    storage.Module,
    worker.Module,
    api.Module,
)
