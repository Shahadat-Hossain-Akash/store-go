CREATE TABLE `users` (
    `id` CHAR(36) PRIMARY KEY NOT NULL DEFAULT (UUID()),
    `name` VARCHAR(255),
    `email` VARCHAR(255) NOT NULL UNIQUE,
    `password` VARCHAR(255) NOT NULL,
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE `roles` (
    `id` VARCHAR(20) PRIMARY KEY,
    `name` VARCHAR(50) NOT NULL
);

CREATE TABLE `user_roles` (
    `user_id` CHAR(36) NOT NULL,
    `role_id` VARCHAR(20) NOT NULL,
    PRIMARY KEY (user_id, role_id),
    CONSTRAINT fk_user_roles_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_user_roles_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE
);