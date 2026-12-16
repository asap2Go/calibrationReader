package a2l


type readWriteKeyword struct {
	value    bool
	valueSet bool
}

func parseReadWrite(tok *tokenGenerator) (readWriteKeyword, error) {
	rw := readWriteKeyword{}
	var err error
	if !rw.valueSet {
		rw.value = true
		rw.valueSet = true
		log.Debug("readWrite value successfully parsed")
	}
	return rw, err
}
