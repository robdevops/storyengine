package clr

// FieldData is the first n bytes of the data a field has at an RVA, as
// a compiler gives the hidden field that a static array of constants is
// copied from (ldtoken of the field, then
// RuntimeHelpers.InitializeArray). tok is the field's token, as
// ldtoken's operand; false if it is no field of a, has no such data, or
// the data is shorter than n bytes in the file.
func (a *Assembly) FieldData(tok uint32, n int) ([]byte, bool) {
	if tok>>24 != tField || n < 0 {
		return nil, false
	}
	row := tok & 0xffffff
	if row == 0 || row > a.rows(tField) {
		return nil, false
	}
	for r := uint32(1); r <= a.rows(tFieldRVA); r++ {
		if a.tabs.cell(tFieldRVA, r, 1) != row {
			continue
		}
		b := a.at(a.tabs.cell(tFieldRVA, r, 0), uint32(n))
		if b == nil && n > 0 {
			return nil, false
		}
		return append([]byte(nil), b...), true
	}
	return nil, false
}
