-- 仅在已成功拆表且确需恢复旧版服务时使用。停写并备份后执行。
-- 使用最新正文回填，保留迁移以来新增和修改的曲谱。拆出的表改名留存。
USE music_score;
SET NAMES utf8mb4;
DROP PROCEDURE IF EXISTS rollback_score_content_v1;
DELIMITER $$
CREATE PROCEDURE rollback_score_content_v1()
BEGIN
 DECLARE EXIT HANDLER FOR SQLEXCEPTION
 BEGIN
  ROLLBACK;
  RESIGNAL;
 END;
 IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='score_content_before_rollback')
 OR EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='score' AND column_name='content') THEN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Rollback target already exists. Check schema first.';
 END IF;
 IF EXISTS (SELECT 1 FROM score s LEFT JOIN score_content c ON s.id=c.score_id
   WHERE c.score_id IS NULL OR NOT (c.version <=> SHA2(c.content,256))) THEN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Missing or invalid score content. Stop rollback.';
 END IF;
 ALTER TABLE score ADD COLUMN content LONGTEXT NULL AFTER score_type;
 START TRANSACTION;
 UPDATE score s JOIN score_content c ON s.id=c.score_id
 SET s.content=c.content, s.updated_at=s.updated_at;
 IF EXISTS (SELECT 1 FROM score s LEFT JOIN score_content c ON s.id=c.score_id
   WHERE s.content IS NULL OR NOT (BINARY c.content <=> BINARY s.content)) THEN
  SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT='Rollback verification failed. Keep writers stopped.';
 END IF;
 COMMIT;
 ALTER TABLE score MODIFY COLUMN content LONGTEXT NOT NULL;
 RENAME TABLE score_content TO score_content_before_rollback;
 ALTER TABLE score_content_before_rollback DROP FOREIGN KEY fk_score_content_score;
 SELECT 'ROLLBACK_OK' AS migration_status,COUNT(*) AS scores FROM score;
END$$
DELIMITER ;
CALL rollback_score_content_v1();
DROP PROCEDURE IF EXISTS rollback_score_content_v1;
