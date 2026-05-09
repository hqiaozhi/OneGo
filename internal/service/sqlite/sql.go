package sqlite

func getUserSql() string {
	return `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(100) DEFAULT '',
    email VARCHAR(100) DEFAULT '',
    is_admin INTEGER NOT NULL DEFAULT 0,
    totp_secret VARCHAR(255) DEFAULT '',
    two_factor_enabled INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
}

func getCategorySql() string {
	return `
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    name VARCHAR(100) NOT NULL,
    parent_id INTEGER DEFAULT 0,
    icon TEXT DEFAULT '',
    sort INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`
}

func getBookmarkSql() string {
	return `
CREATE TABLE IF NOT EXISTS bookmarks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    category_id INTEGER DEFAULT 0,
    name VARCHAR(255) NOT NULL,
    url TEXT NOT NULL,
    description TEXT DEFAULT '',
    icon TEXT DEFAULT '',
    tags TEXT DEFAULT '',
    visit_count INTEGER DEFAULT 0,
    is_public INTEGER DEFAULT 0,
    sort INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE SET NULL
);
`
}

func getUserSettingsSql() string {
	return `
CREATE TABLE IF NOT EXISTS user_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL UNIQUE,
    theme VARCHAR(20) DEFAULT 'dark',
    view_mode VARCHAR(20) DEFAULT 'grid',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`
}

func getGitConfigSql() string {
	return `
CREATE TABLE IF NOT EXISTS git_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL UNIQUE,
    repo_url TEXT DEFAULT '',
    private_key TEXT DEFAULT '',
    public_key TEXT DEFAULT '',
    branch VARCHAR(100) DEFAULT 'main',
    path TEXT DEFAULT '/',
    author_name VARCHAR(100) DEFAULT '',
    author_email VARCHAR(100) DEFAULT '',
    last_sync_at DATETIME DEFAULT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
`
}
