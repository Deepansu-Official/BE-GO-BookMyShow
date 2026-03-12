// Database package contains all functions , variables and errors related to the database
package database

import "errors"

var (
    // ErrDatabaseUnavailable is used when the GORM instance cannot be retrieved
    ErrDatabaseUnavailable = errors.New("database instance unavailable")
    
    // ErrDatabaseUnreachable is used when the DB is there, but Ping() fails
    ErrDatabaseUnreachable = errors.New("database unreachable")
)
