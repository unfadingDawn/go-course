package usecase

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/unfadingdawn/go-course/internal/domain"
)

type MovieIndexer interface {
	AddMovie(ctx context.Context, version string, id int, words []string) error
	PublishVersion(ctx context.Context, version string) error
}

type IndexRepository interface {
	GetAllMovies(ctx context.Context) ([]domain.Movie, error)
}

type MovieIndexBuilder struct {
	store IndexRepository
	index MovieIndexer
}

func NewMovieIndexBuilder(store IndexRepository, index MovieIndexer) *MovieIndexBuilder {
	return &MovieIndexBuilder{store: store, index: index}
}

func (b *MovieIndexBuilder) Build(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	movies, err := b.store.GetAllMovies(ctx)
	if err != nil {
		return fmt.Errorf("load movies for indexing: %w", err)
	}
	version := rand.Text()
	for _, movie := range movies {
		if err := ctx.Err(); err != nil {
			return err
		}
		words := tokenize(movie.Title + " " + movie.Director)
		if err := b.index.AddMovie(ctx, version, movie.ID, words); err != nil {
			return fmt.Errorf("build index for movie %d: %w", movie.ID, err)
		}
	}
	if err := b.index.PublishVersion(ctx, version); err != nil {
		return fmt.Errorf("publish movie index version: %w", err)
	}
	return nil
}
