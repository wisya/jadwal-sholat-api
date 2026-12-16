package data

import _ "embed"

//go:embed cities.json
var CitiesJSON []byte

//go:embed sihat.zip
var SIHAT string
