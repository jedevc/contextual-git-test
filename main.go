package main

import (
	"context"
	"dagger/foo/internal/dagger"
)

type Foo struct{}

func (m *Foo) Thing(
	ctx context.Context,
	// +defaultGit="."
	repo *dagger.GitRef,
) (string, error) {
	return repo.Commit(ctx)
}
