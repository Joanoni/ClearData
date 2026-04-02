package models

// AppConfig is the top-level structure parsed from config.json.
type AppConfig struct {
	AppName         string        `json:"app_name"`
	LogoPath        string        `json:"logo_path"`
	TargetExcelPath string        `json:"target_excel_path"`
	BackupPolicy    BackupPolicy  `json:"backup_policy"`
	HomeDashboard   HomeDashboard `json:"home_dashboard"`
	Sheets          []SheetConfig `json:"sheets"`
}

// BackupPolicy defines when and how many backups are retained.
type BackupPolicy struct {
	ModificationsThreshold int `json:"modifications_threshold"`
	MaxBackupsToKeep       int `json:"max_backups_to_keep"`
}

// HomeDashboard holds UI-level dashboard settings.
type HomeDashboard struct {
	RecentItemsCount int `json:"recent_items_count"`
}

// SheetConfig describes a single Excel sheet and its column schema.
type SheetConfig struct {
	SheetName       string         `json:"sheet_name"`
	DataStartRow    int            `json:"data_start_row"`
	DataStartColumn string         `json:"data_start_column"`
	Columns         []ColumnConfig `json:"columns"`
}

// ColumnConfig describes a single column within a sheet.
type ColumnConfig struct {
	DisplayName   string   `json:"display_name"`
	Type          string   `json:"type"` // "number" | "text" | "date" | "select"
	DateFormat    *string  `json:"date_format"`
	SelectOptions []string `json:"select_options"`
	IsRequired    bool     `json:"is_required"`
	IsPrimaryKey  bool     `json:"is_primary_key"`
	ShowInList    bool     `json:"show_in_list"`
}
