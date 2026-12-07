package evidence

import "context"

// Replay проверяет цепочку потока и сворачивает события fold-функцией
// модуля-владельца (evidence не знает доменных типов, docs/02/05 §4).
func Replay[S any](ctx context.Context, store Store, stream string, fold func([]Event) (S, error)) (S, error) {
	var zero S
	evs, err := store.Read(ctx, stream)
	if err != nil {
		return zero, err
	}
	return fold(evs)
}
