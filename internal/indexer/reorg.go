package indexer

type StoredBlock struct {
	Number     int64
	Hash       string
	ParentHash string
}

func ReorgDetected(previous StoredBlock, nextParentHash string) bool {
	return previous.Number >= 0 && previous.Hash != "" && previous.Hash != nextParentHash
}
