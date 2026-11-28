CREATE TABLE IF NOT EXISTS dokumen (
    id    VARCHAR(32)  NOT NULL PRIMARY KEY,
    judul VARCHAR(255) NOT NULL,
    tahun INT          NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS log_dokumen (
    id         BIGINT      NOT NULL AUTO_INCREMENT PRIMARY KEY,
    dokumen_id VARCHAR(32) NOT NULL,
    aksi       VARCHAR(64) NOT NULL,
    created_at TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_dokumen_id (dokumen_id)
) ENGINE=InnoDB;
