CREATE TABLE users (
    id_users BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(191) NOT NULL,
    password VARCHAR(255) NOT NULL,
    timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Jakarta',
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    UNIQUE KEY uq_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE wallets (
    id_wallets BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    id_users BIGINT UNSIGNED NOT NULL,
    main_balance BIGINT NOT NULL DEFAULT 0,
    savings_balance BIGINT NOT NULL DEFAULT 0,
    updated_at DATETIME(3) NOT NULL,
    UNIQUE KEY uq_wallets_user (id_users),
    CONSTRAINT fk_wallets_user FOREIGN KEY (id_users) REFERENCES users(id_users) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE daily_sessions (
    id_daily_sessions BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    id_users BIGINT UNSIGNED NOT NULL,
    session_date DATE NOT NULL,
    timezone VARCHAR(64) NOT NULL,
    status ENUM('OPEN', 'CLOSED_MANUAL', 'CLOSED_AUTO') NOT NULL DEFAULT 'OPEN',
    total_allowance BIGINT NOT NULL DEFAULT 0,
    total_expense BIGINT NOT NULL DEFAULT 0,
    total_manual_saving BIGINT NOT NULL DEFAULT 0,
    swept_to_savings BIGINT NOT NULL DEFAULT 0,
    closed_at DATETIME(3) NULL,
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    UNIQUE KEY uq_daily_sessions_user_date (id_users, session_date),
    INDEX idx_daily_sessions_status (id_users, status, session_date),
    CONSTRAINT fk_daily_sessions_user FOREIGN KEY (id_users) REFERENCES users(id_users) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE wallet_mutations (
    id_wallet_mutations BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    id_users BIGINT UNSIGNED NOT NULL,
    id_daily_sessions BIGINT UNSIGNED NULL,
    type ENUM('TOPUP', 'DEDUCT', 'ALLOWANCE_OUT', 'ALLOWANCE_REFUND') NOT NULL,
    amount BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    note VARCHAR(255) NOT NULL DEFAULT '',
    occurred_at DATETIME(3) NOT NULL,
    created_at DATETIME(3) NOT NULL,
    INDEX idx_wallet_mutations_user_occurred (id_users, occurred_at DESC),
    CONSTRAINT fk_wallet_mutations_user FOREIGN KEY (id_users) REFERENCES users(id_users) ON DELETE CASCADE,
    CONSTRAINT fk_wallet_mutations_session FOREIGN KEY (id_daily_sessions) REFERENCES daily_sessions(id_daily_sessions) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE allowance_entries (
    id_allowance_entries BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    id_daily_sessions BIGINT UNSIGNED NOT NULL,
    id_users BIGINT UNSIGNED NOT NULL,
    amount BIGINT NOT NULL,
    note VARCHAR(255) NOT NULL DEFAULT '',
    occurred_at DATETIME(3) NOT NULL,
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    INDEX idx_allowance_entries_session_occurred (id_daily_sessions, occurred_at ASC),
    CONSTRAINT fk_allowance_entries_session FOREIGN KEY (id_daily_sessions) REFERENCES daily_sessions(id_daily_sessions) ON DELETE CASCADE,
    CONSTRAINT fk_allowance_entries_user FOREIGN KEY (id_users) REFERENCES users(id_users) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE daily_transactions (
    id_daily_transactions BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    id_daily_sessions BIGINT UNSIGNED NOT NULL,
    id_users BIGINT UNSIGNED NOT NULL,
    type ENUM('EXPENSE', 'MANUAL_SAVING') NOT NULL,
    amount BIGINT NOT NULL,
    note VARCHAR(255) NOT NULL DEFAULT '',
    occurred_at DATETIME(3) NOT NULL,
    created_at DATETIME(3) NOT NULL,
    updated_at DATETIME(3) NOT NULL,
    INDEX idx_daily_transactions_session_occurred (id_daily_sessions, occurred_at ASC),
    CONSTRAINT fk_daily_transactions_session FOREIGN KEY (id_daily_sessions) REFERENCES daily_sessions(id_daily_sessions) ON DELETE CASCADE,
    CONSTRAINT fk_daily_transactions_user FOREIGN KEY (id_users) REFERENCES users(id_users) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE savings_ledger (
    id_savings_ledger BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    id_users BIGINT UNSIGNED NOT NULL,
    id_daily_sessions BIGINT UNSIGNED NOT NULL,
    id_daily_transactions BIGINT UNSIGNED NULL,
    source ENUM('MANUAL_SAVING', 'AUTO_SWEEP', 'SAVING_EDIT_ADJUSTMENT') NOT NULL,
    amount BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    note VARCHAR(255) NOT NULL DEFAULT '',
    occurred_at DATETIME(3) NOT NULL,
    created_at DATETIME(3) NOT NULL,
    INDEX idx_savings_ledger_user_occurred (id_users, occurred_at DESC),
    CONSTRAINT fk_savings_ledger_user FOREIGN KEY (id_users) REFERENCES users(id_users) ON DELETE CASCADE,
    CONSTRAINT fk_savings_ledger_session FOREIGN KEY (id_daily_sessions) REFERENCES daily_sessions(id_daily_sessions) ON DELETE CASCADE,
    CONSTRAINT fk_savings_ledger_tx FOREIGN KEY (id_daily_transactions) REFERENCES daily_transactions(id_daily_transactions) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
