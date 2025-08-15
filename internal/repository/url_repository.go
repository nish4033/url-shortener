package repository

import "url-shortener/internal/models"

type URLRepository interface {
	Save(mapping models.URLMapping) error
	Get(short string) (models.URLMapping, bool)
}

type memoryRepo struct {
	data map[string]string
}

func NewMemoryRepo() URLRepository {
	return &memoryRepo{data: make(map[string]string)}
}

func (r *memoryRepo) Save(mapping models.URLMapping) error {
	r.data[mapping.ShortURL] = mapping.LongURL
	return nil
}

func (r *memoryRepo) Get(short string) (models.URLMapping, bool) {
	long, ok := r.data[short]
	return models.URLMapping{ShortURL: short, LongURL: long}, ok
}
