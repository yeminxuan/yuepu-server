-- MySQL 8.4。先停止所有曲谱写入并做独立备份，再用 mysql 客户端执行。
-- DDL 会隐式提交。保留 score_before_content_split 作为本次迁移前的快照。
USE music_score;
SET NAMES utf8mb4;

DROP PROCEDURE IF EXISTS migrate_score_content_v1;
DELIMITER $$
CREATE PROCEDURE migrate_score_content_v1()
BEGIN
 DECLARE old_column INT DEFAULT 0;
 DECLARE total BIGINT DEFAULT 0;
 DECLARE EXIT HANDLER FOR SQLEXCEPTION
 BEGIN
  ROLLBACK;
  RESIGNAL;
 END;

 SELECT COUNT(*) INTO old_column FROM information_schema.columns
 WHERE table_schema=DATABASE() AND table_name='score' AND column_name='content';
 SELECT COUNT(*) INTO total FROM score;

 IF old_column=1 THEN
  CREATE TABLE IF NOT EXISTS score_before_content_split LIKE score;
  CREATE TABLE IF NOT EXISTS score_content (
   score_id BIGINT UNSIGNED PRIMARY KEY,
   content LONGTEXT NOT NULL,
   version CHAR(64) CHARACTER SET ascii COLLATE ascii_bin GENERATED ALWAYS AS (SHA2(content,256)) STORED,
   updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
   CONSTRAINT fk_score_content_score FOREIGN KEY (score_id) REFERENCES score(id) ON DELETE CASCADE
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

  START TRANSACTION;
  -- 仅补缺失行，遇到同 ID 不同内容时由下方校验中止，不覆盖任一份数据。
  INSERT INTO score_before_content_split
   SELECT s.* FROM score s LEFT JOIN score_before_content_split b ON b.id=s.id WHERE b.id IS NULL;
  INSERT INTO score_content(score_id,content,updated_at)
   SELECT s.id,s.content,s.updated_at FROM score s LEFT JOIN score_content c ON c.score_id=s.id
   WHERE c.score_id IS NULL;

  IF (SELECT COUNT(*) FROM score_before_content_split) <> total
   OR (SELECT COUNT(*) FROM score_content) <> total
   OR EXISTS (
    SELECT 1 FROM score s
    LEFT JOIN score_before_content_split b ON b.id=s.id
    LEFT JOIN score_content c ON c.score_id=s.id
    WHERE b.id IS NULL OR c.score_id IS NULL
     OR NOT (BINARY b.content <=> BINARY s.content)
     OR NOT (BINARY c.content <=> BINARY s.content)
     OR NOT (c.version <=> SHA2(s.content,256))
     OR NOT (c.updated_at <=> s.updated_at)
     OR b.user_id<>s.user_id OR b.created_at<>s.created_at OR b.updated_at<>s.updated_at
     OR BINARY b.title<>BINARY s.title OR BINARY b.artist<>BINARY s.artist OR BINARY b.score_type<>BINARY s.score_type
   ) THEN
   SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Score backup or content mismatch. Original column retained.';
  END IF;
  COMMIT;
 END IF;

 -- 已完成的迁移可重复执行，只检查当前表，不回填已删除的曲谱。
 IF NOT EXISTS (SELECT 1 FROM information_schema.columns
   WHERE table_schema=DATABASE() AND table_name='score_content' AND column_name='version'
   AND extra LIKE '%STORED GENERATED%')
  OR NOT EXISTS (SELECT 1 FROM information_schema.referential_constraints
   WHERE constraint_schema=DATABASE() AND table_name='score_content' AND referenced_table_name='score' AND delete_rule='CASCADE')
  OR (SELECT COUNT(*) FROM score_content)<>total
  OR EXISTS (SELECT 1 FROM score s LEFT JOIN score_content c ON c.score_id=s.id
    WHERE c.score_id IS NULL OR NOT (c.version <=> SHA2(c.content,256))) THEN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Score content schema or checksum invalid. Stop deployment.';
 END IF;
 IF old_column=1 THEN
  ALTER TABLE score DROP COLUMN content;
 END IF;
 SELECT 'OK' AS migration_status, total AS scores, COUNT(*) AS contents FROM score_content;
END$$
DELIMITER ;
CALL migrate_score_content_v1();
DROP PROCEDURE IF EXISTS migrate_score_content_v1;
