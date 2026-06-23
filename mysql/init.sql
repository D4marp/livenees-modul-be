CREATE DATABASE IF NOT EXISTS `liveness_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE `liveness_db`;

-- Drop tables if they exist to start clean
DROP TABLE IF EXISTS `verification_results`;
DROP TABLE IF EXISTS `verification_sessions`;
DROP TABLE IF EXISTS `faces`;

-- Table: faces
CREATE TABLE `faces` (
    `id` INT AUTO_INCREMENT PRIMARY KEY,
    `face_uuid` VARCHAR(36) NOT NULL UNIQUE,
    `fullname` VARCHAR(255) NOT NULL,
    `image_path` VARCHAR(255) NOT NULL,
    `embedding` TEXT NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Table: verification_sessions
CREATE TABLE `verification_sessions` (
    `id` INT AUTO_INCREMENT PRIMARY KEY,
    `session_id` VARCHAR(36) NOT NULL UNIQUE,
    `challenge` VARCHAR(50) NOT NULL,
    `status` VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Table: verification_results
CREATE TABLE `verification_results` (
    `id` INT AUTO_INCREMENT PRIMARY KEY,
    `session_id` VARCHAR(36) NOT NULL,
    `face_uuid` VARCHAR(36) DEFAULT NULL,
    `matched` TINYINT(1) NOT NULL,
    `liveness` TINYINT(1) NOT NULL,
    `similarity` FLOAT NOT NULL,
    `image_path` VARCHAR(255) NOT NULL,
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT `fk_results_session` FOREIGN KEY (`session_id`) REFERENCES `verification_sessions` (`session_id`) ON DELETE CASCADE
) ENGINE=InnoDB;
