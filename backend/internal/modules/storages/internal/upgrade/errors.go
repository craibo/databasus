package upgrade

import "errors"

//nolint:staticcheck // Operator recovery guidance must match the SQL migration verbatim.
var ErrRcloneRetired = errors.New("Databasus 3.67.1 supports rclone storages. " +
	"Roll back to Databasus 3.67.1 and remove all rclone storages before upgrading, " +
	"or continue using 3.67.1.")
