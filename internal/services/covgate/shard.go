package covgate

import (
	"fmt"
	"strconv"
	"strings"
)

type shard struct {
	index int
	count int
}

func parseShard(text string) (shard, error) {
	if text == "" {
		return shard{index: 1, count: 1}, nil
	}
	indexText, countText, _ := strings.Cut(text, "/")
	index, indexErr := strconv.Atoi(indexText)
	count, countErr := strconv.Atoi(countText)
	if indexErr != nil || countErr != nil || index < 1 || index > count {
		return shard{}, fmt.Errorf(
			"invalid shard %q: want index/count, such as 1/2", text,
		)
	}
	return shard{index: index, count: count}, nil
}

func (s shard) pick(items []workItem) []workItem {
	picked := make([]workItem, 0, len(items)/s.count+1)
	for i := s.index - 1; i < len(items); i += s.count {
		picked = append(picked, items[i])
	}
	return picked
}
