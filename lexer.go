package main

func show(v []token) string {
	s := "["
	for i := 0; i < len(v); i++ {
		if i > 0 {
			s += ", "
		}
		typeName := tokenName(v[i].typ)
		s += "\"" + v[i].lexeme + ":" + typeName + "\""
	}
	return s + "]"
}