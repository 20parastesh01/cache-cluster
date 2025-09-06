package node

import (
	"hash/fnv"
)

func NodeIndex(key string, totalNodes int) uint32 {
	h := fnv.New32a()
	h.Write([]byte(key))
	hashResult := h.Sum32()
	nodeIndex := hashResult % uint32(totalNodes)

	return nodeIndex
}
