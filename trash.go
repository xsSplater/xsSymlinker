package main

import (
	"context"

	"github.com/xsSplater/xsstrashy"
)

// moveToTrash отправляет указанный путь в системную корзину
// (использует вашу библиотеку xsstrashy, как в SMQ2).
func moveToTrash(path string) error {
	return xsstrashy.MoveContext(context.Background(), path)
}
