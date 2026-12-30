// Package kniga gives programs the module of the ledger of BukhOps. The
// обработчик itself reads it from its image.
package kniga

import _ "embed"

// Module is the text of the operator glavnaya-kniga.
//
//go:embed Обработка.bsl
var Module string
