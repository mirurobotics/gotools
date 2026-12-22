package covgate

import (
	"fmt"
	"strconv"
	"strings"
)

func selectShard(items []workItem, shard string) ([]workItem, error) {
	if shard == "" {
		return items, nil
	}
	indexText, countText, _ := strings.Cut(shard, "/")
	index, indexErr := strconv.Atoi(indexText)
	count, countErr := strconv.Atoi(countText)
	if indexErr != nil || countErr != nil || index < 1 || index > count {
		return nil, fmt.Errorf("invalid shard %q: want index/count, such as 1/2", shard)
	}

	selected := make([]workItem, 0, len(items)/count+1)
	for i := index - 1; i < len(items); i += count {
		selected = append(selected, items[i])
	}
	return selected, nil
}
