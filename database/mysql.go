package database

var connection string

// init akan otomatis dijalankan ketika package ini di-import
func init() {
	connection = "MySQL"
}

func GetDatabase() string {
	return connection
}
