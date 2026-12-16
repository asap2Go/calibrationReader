package a2l

// staticRecordLayoutKeyword is STATIC_RECORD_LAYOUT: every element of the
// record stays where it is for the largest number of axis points, whatever
// the actual number is. Without it the elements follow each other for the
// actual number of points.
type staticRecordLayoutKeyword struct {
	value    bool
	valueSet bool
}

func parseStaticRecordLayout(tok *tokenGenerator) (staticRecordLayoutKeyword, error) {
	srl := staticRecordLayoutKeyword{}
	var err error
	if !srl.valueSet {
		srl.value = true
		srl.valueSet = true
		log.Debug("staticRecordLayout value successfully parsed")
	}
	return srl, err
}
