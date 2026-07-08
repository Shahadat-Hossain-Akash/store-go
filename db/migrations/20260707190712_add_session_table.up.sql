CREATE TABLE `sessions` (
    `id` VARCHAR(255) PRIMARY KEY NOT NULL,
    `email` VARCHAR(255) NOT NULL,
    `refresh_token` VARCHAR(512) NOT NULL,
    `is_revoked` BOOLEAN DEFAULT false,
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `expires_at` DATETIME
)