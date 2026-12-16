-- =============================================================================
-- Clinic Modernization & Bahmni Integration Workbench
-- Migration 001 — synthetic legacy registration and physical-chart schema
-- Target engine: MySQL 8.4 LTS, InnoDB, utf8mb4
--
-- IMPORTANT: This is a SYNTHETIC DEMONSTRATION schema. It is NOT the clinic's
-- production schema, whose engine, version and structure have not been
-- independently verified. The chart-volume model is based on prior design work
-- and remains subject to validation against the real clinic workflow.
-- =============================================================================

SET NAMES utf8mb4 COLLATE utf8mb4_0900_ai_ci;

-- Records which migrations/seeds have been applied to this database.
CREATE TABLE schema_migrations (
  version      VARCHAR(50)  NOT NULL,
  description  VARCHAR(255) NOT NULL,
  applied_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (version)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- -----------------------------------------------------------------------------
-- Clinic staff and providers (minimal: only what visits need)
-- -----------------------------------------------------------------------------
CREATE TABLE staff (
  id          INT UNSIGNED NOT NULL AUTO_INCREMENT,
  staff_code  VARCHAR(20)  NOT NULL,          -- business identifier, e.g. SYN-STF-001
  first_name  VARCHAR(100) NOT NULL,
  last_name   VARCHAR(100) NOT NULL,
  role        ENUM('receptionist','records_clerk','nurse','clinical_officer','doctor','administrator') NOT NULL,
  is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_staff_code (staff_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- A provider is a staff member who sees patients. One staff row -> at most one provider row.
CREATE TABLE providers (
  id             INT UNSIGNED NOT NULL AUTO_INCREMENT,
  staff_id       INT UNSIGNED NOT NULL,
  provider_type  ENUM('doctor','clinical_officer','nurse') NOT NULL,
  specialty      VARCHAR(100) NULL,
  is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
  PRIMARY KEY (id),
  UNIQUE KEY uq_providers_staff (staff_id),
  CONSTRAINT fk_providers_staff FOREIGN KEY (staff_id) REFERENCES staff (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- -----------------------------------------------------------------------------
-- Patients
--   id                 surrogate primary key: internal, meaningless, never shown as "the" ID
--   legacy_patient_id  business identifier receptionists use today: preserved verbatim
-- -----------------------------------------------------------------------------
CREATE TABLE patients (
  id                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  legacy_patient_id  VARCHAR(30)  NOT NULL,
  first_name         VARCHAR(100) NOT NULL,
  last_name          VARCHAR(100) NOT NULL,
  sex                ENUM('female','male','unknown') NOT NULL,
  date_of_birth      DATE         NULL,          -- NULL = not recorded in legacy data
  phone_number       VARCHAR(20)  NULL,          -- synthetic format SYN-07xx-nnnnnn
  national_id_ref    VARCHAR(20)  NULL,          -- synthetic format SYN-NID-nnnnnnn
  status             ENUM('active','inactive','deceased','needs_review') NOT NULL DEFAULT 'active',
  review_reason      VARCHAR(255) NULL,
  registration_date  DATE         NOT NULL,
  created_at         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_patients_legacy_id (legacy_patient_id),
  -- Unique when present; MySQL allows many NULLs in a UNIQUE index.
  UNIQUE KEY uq_patients_national_id_ref (national_id_ref),
  KEY idx_patients_status (status),
  CONSTRAINT chk_patients_review_reason
    CHECK (status <> 'needs_review' OR review_reason IS NOT NULL),
  CONSTRAINT chk_patients_dob_before_registration
    CHECK (date_of_birth IS NULL OR date_of_birth <= registration_date)
  -- NOTE: name/phone search indexes are intentionally deferred to Future
  -- Feature 1 (advanced patient and chart search).
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- Identifiers a patient or chart was previously known by (renumbering,
-- re-registration, merged records). Historical values are kept, never overwritten.
CREATE TABLE patient_identifier_history (
  id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  patient_id        BIGINT UNSIGNED NOT NULL,
  identifier_type   ENUM('legacy_patient_id','legacy_chart_number') NOT NULL,
  identifier_value  VARCHAR(30)  NOT NULL,
  valid_from        DATE         NULL,
  valid_to          DATE         NULL,
  note              VARCHAR(255) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_identifier_history_value (identifier_type, identifier_value),
  KEY idx_identifier_history_patient (patient_id),
  CONSTRAINT fk_identifier_history_patient FOREIGN KEY (patient_id) REFERENCES patients (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT chk_identifier_history_dates
    CHECK (valid_from IS NULL OR valid_to IS NULL OR valid_from <= valid_to)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- -----------------------------------------------------------------------------
-- Physical charts: patient 1 -> N charts (usually 1), chart 1 -> N volumes
-- -----------------------------------------------------------------------------
CREATE TABLE patient_charts (
  id                   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  patient_id           BIGINT UNSIGNED NOT NULL,
  legacy_chart_number  VARCHAR(30) NOT NULL,     -- printed on the physical folder: preserved verbatim
  status               ENUM('active','archived','merged','missing') NOT NULL DEFAULT 'active',
  created_at           DATETIME    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_charts_legacy_number (legacy_chart_number),
  KEY idx_charts_patient (patient_id),
  CONSTRAINT fk_charts_patient FOREIGN KEY (patient_id) REFERENCES patients (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- One row per physical filing slot. Display form:
--   Records Room A -> Cabinet 2 -> Shelf 4 -> File 18
CREATE TABLE chart_locations (
  id             INT UNSIGNED NOT NULL AUTO_INCREMENT,
  records_room   VARCHAR(50)  NOT NULL,           -- e.g. "Records Room A"
  cabinet        SMALLINT UNSIGNED NOT NULL,
  unit_type      ENUM('shelf','drawer') NOT NULL,
  unit_number    SMALLINT UNSIGNED NOT NULL,
  file_position  SMALLINT UNSIGNED NOT NULL,
  description    VARCHAR(255) NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_locations_physical_address (records_room, cabinet, unit_type, unit_number, file_position),
  CONSTRAINT chk_locations_positive
    CHECK (cabinet > 0 AND unit_number > 0 AND file_position > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- A thick chart is split into numbered physical volumes, each in its own slot.
-- ASSUMPTION (to validate with the clinic): one volume occupies one slot.
CREATE TABLE chart_volumes (
  id             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  chart_id       BIGINT UNSIGNED NOT NULL,
  volume_number  SMALLINT UNSIGNED NOT NULL,
  location_id    INT UNSIGNED NOT NULL,             -- home filing slot
  status         ENUM('on_shelf','checked_out','archived','missing') NOT NULL DEFAULT 'on_shelf',
  created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY uq_volumes_chart_number (chart_id, volume_number),   -- also serves the chart_id FK
  UNIQUE KEY uq_volumes_location (location_id),
  CONSTRAINT fk_volumes_chart FOREIGN KEY (chart_id) REFERENCES patient_charts (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT fk_volumes_location FOREIGN KEY (location_id) REFERENCES chart_locations (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT chk_volumes_number_positive CHECK (volume_number >= 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- -----------------------------------------------------------------------------
-- Visits (basic: date, status, provider). Clinical documentation belongs in Bahmni.
-- -----------------------------------------------------------------------------
CREATE TABLE visits (
  id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  patient_id   BIGINT UNSIGNED NOT NULL,
  provider_id  INT UNSIGNED    NULL,
  visit_date   DATE            NOT NULL,
  status       ENUM('scheduled','checked_in','completed','cancelled','no_show') NOT NULL,
  created_at   DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  -- Serves the patient_id FK and "visits for patient, newest first".
  KEY idx_visits_patient_date (patient_id, visit_date),
  KEY idx_visits_provider (provider_id),
  CONSTRAINT fk_visits_patient FOREIGN KEY (patient_id) REFERENCES patients (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT fk_visits_provider FOREIGN KEY (provider_id) REFERENCES providers (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- -----------------------------------------------------------------------------
-- Next of kin (minimal; not exposed by the initial API — data minimization)
-- -----------------------------------------------------------------------------
CREATE TABLE next_of_kin (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  patient_id    BIGINT UNSIGNED NOT NULL,
  full_name     VARCHAR(200) NOT NULL,
  relationship  VARCHAR(50)  NOT NULL,
  phone_number  VARCHAR(20)  NULL,
  PRIMARY KEY (id),
  KEY idx_next_of_kin_patient (patient_id),
  CONSTRAINT fk_next_of_kin_patient FOREIGN KEY (patient_id) REFERENCES patients (id)
    ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT INTO schema_migrations (version, description)
VALUES ('001', 'synthetic legacy registration and physical-chart schema');
