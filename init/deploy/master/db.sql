-- MySQL dump 10.13  Distrib 5.7.44, for Linux (x86_64)
--
-- Host: localhost    Database: blog3
-- ------------------------------------------------------
-- Server version	5.7.44-log

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
use blog3;
--
-- Table structure for table `article_diggs`
--

DROP TABLE IF EXISTS `article_diggs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `article_diggs` (
                                 `user_id` bigint(20) unsigned DEFAULT NULL,
                                 `article_id` bigint(20) unsigned DEFAULT NULL,
                                 `create_at` datetime(3) DEFAULT NULL,
                                 `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                 `created_at` datetime(3) DEFAULT NULL,
                                 `updated_at` datetime(3) DEFAULT NULL,
                                 PRIMARY KEY (`id`),
                                 UNIQUE KEY `idx_name` (`user_id`,`article_id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `article_diggs`
--

LOCK TABLES `article_diggs` WRITE;
/*!40000 ALTER TABLE `article_diggs` DISABLE KEYS */;
INSERT INTO `article_diggs` VALUES (1,1,'2024-12-30 10:45:11.837',2,'2024-12-30 10:45:11.837','2024-12-30 10:45:11.837');
/*!40000 ALTER TABLE `article_diggs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `articles`
--

DROP TABLE IF EXISTS `articles`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `articles` (
                            `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                            `created_at` datetime(3) DEFAULT NULL,
                            `updated_at` datetime(3) DEFAULT NULL,
                            `title` varchar(32) NOT NULL,
                            `abstract` varchar(256) DEFAULT NULL,
                            `content` longtext NOT NULL,
                            `category_id` bigint(20) unsigned DEFAULT NULL,
                            `tags` longtext,
                            `cover` varchar(256) DEFAULT NULL,
                            `user_id` bigint(20) unsigned NOT NULL,
                            `look_count` bigint(20) DEFAULT '0',
                            `digg_count` bigint(20) DEFAULT '0',
                            `comment_count` bigint(20) DEFAULT '0',
                            `collect_count` bigint(20) DEFAULT '0',
                            `open_comment` tinyint(1) DEFAULT '1',
                            `status` tinyint(4) DEFAULT '0',
                            PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=12 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `articles`
--

LOCK TABLES `articles` WRITE;
/*!40000 ALTER TABLE `articles` DISABLE KEYS */;
INSERT INTO `articles` VALUES (1,'2025-01-05 12:24:13.691','2025-01-05 12:24:13.691','hello','你好呀你好呀\n','你好呀你好呀',NULL,'go,java','xxx',1,0,1,1,2,1,3),(2,'2025-01-05 12:24:31.915','2025-01-05 12:24:31.915','dddd','wwddd\n','wwddd',NULL,'go,python','xxx',1,0,4,3,5,1,3),(3,'2025-01-05 12:24:45.387','2025-01-05 12:24:45.387','时代的','eee\n','eee',NULL,'python','xxx',1,0,2,5,1,1,3),(4,'2025-01-05 13:43:52.782','2025-01-05 13:43:52.782','xixiix','','',NULL,'python,go','',0,0,0,0,0,1,0),(6,'2025-01-06 15:27:20.445','2025-01-06 15:29:15.312','dasdsa444444a','jllhhk\n','jllhhk',NULL,'go,python','xxxa',1,0,0,0,0,0,2),(7,'2025-01-06 15:29:50.976','2025-01-06 15:30:14.303','dasdsa444444a','jllhhk\n','jllhhk',NULL,'go,python','xxxa',1,0,0,0,0,0,2),(8,'2025-01-06 15:36:24.662','2025-01-06 15:37:11.543','哈德基督教','jllhhk\n','jllhhk',NULL,'python,java','xxx',1,0,0,0,0,1,3),(9,'2025-01-06 15:38:19.175','2025-01-06 15:39:29.189','哈德基督教','jllhhk\n','jllhhk',NULL,'python,java','xxx',1,0,0,0,0,1,2),(10,'2025-01-06 15:49:36.435','2025-01-06 16:00:21.515','哈德基督教','jllhhk\n','jllhhk',NULL,'python,java','xxx',1,0,0,0,0,1,3);
/*!40000 ALTER TABLE `articles` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `banners`
--

DROP TABLE IF EXISTS `banners`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `banners` (
                           `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                           `created_at` datetime(3) DEFAULT NULL,
                           `updated_at` datetime(3) DEFAULT NULL,
                           `show` tinyint(1) DEFAULT NULL,
                           `cover` longtext,
                           `href` longtext,
                           PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `banners`
--

LOCK TABLES `banners` WRITE;
/*!40000 ALTER TABLE `banners` DISABLE KEYS */;
/*!40000 ALTER TABLE `banners` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `categories`
--

DROP TABLE IF EXISTS `categories`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `categories` (
                              `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                              `created_at` datetime(3) DEFAULT NULL,
                              `updated_at` datetime(3) DEFAULT NULL,
                              `title` varchar(32) DEFAULT NULL,
                              `user_id` bigint(20) unsigned DEFAULT NULL,
                              PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `categories`
--

LOCK TABLES `categories` WRITE;
/*!40000 ALTER TABLE `categories` DISABLE KEYS */;
INSERT INTO `categories` VALUES (1,'2024-12-26 16:33:18.149','2024-12-26 16:33:18.149','python',1);
/*!40000 ALTER TABLE `categories` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `chats`
--

DROP TABLE IF EXISTS `chats`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `chats` (
                         `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                         `created_at` datetime(3) DEFAULT NULL,
                         `updated_at` datetime(3) DEFAULT NULL,
                         `send_user_id` bigint(20) unsigned DEFAULT NULL,
                         `rev_user_id` bigint(20) unsigned DEFAULT NULL,
                         `msg_type` tinyint(4) DEFAULT NULL,
                         `msg` longtext,
                         PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=18 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `chats`
--

LOCK TABLES `chats` WRITE;
/*!40000 ALTER TABLE `chats` DISABLE KEYS */;
INSERT INTO `chats` VALUES (1,'2025-01-01 14:34:17.170','2025-01-01 14:34:17.170',1,2,1,'{\"textMsg\":{\"content\":\"你好\"}}'),(2,'2025-01-01 14:34:17.177','2025-01-01 14:34:17.177',2,1,1,'{\"textMsg\":{\"content\":\"hello\"}}'),(3,'2025-01-01 15:39:59.495','2025-01-01 15:39:59.495',1,2,2,'{\"imageMsg\":{\"src\":\"fsdfsfff\"}}'),(4,'2025-01-01 21:47:51.709','2025-01-01 21:47:51.709',1,3,1,'{\"textMsg\":{\"content\":\"你好\"}}'),(5,'2025-01-01 21:47:51.720','2025-01-01 21:47:51.720',3,1,1,'{\"textMsg\":{\"content\":\"hello\"}}'),(6,'2025-01-01 21:48:10.604','2025-01-01 21:48:10.604',1,3,1,'{\"textMsg\":{\"content\":\"你好\"}}'),(7,'2025-01-01 21:48:10.608','2025-01-01 21:48:10.608',3,1,1,'{\"textMsg\":{\"content\":\"hello\"}}'),(8,'2025-01-02 23:46:55.476','2025-01-02 23:46:55.476',1,2,1,'{\"textMsg\":{\"content\":\"你好\"}}'),(9,'2025-01-02 23:46:55.592','2025-01-02 23:46:55.592',2,1,1,'{\"textMsg\":{\"content\":\"hello\"}}'),(10,'2025-01-02 23:46:55.604','2025-01-02 23:46:55.604',1,2,2,'{\"imageMsg\":{\"src\":\"fsdfsfff\"}}'),(11,'2025-01-02 23:46:55.629','2025-01-02 23:46:55.629',1,2,2,'{\"imageMsg\":{\"src\":\"fff\"}}'),(12,'2025-01-03 21:30:57.858','2025-01-03 21:30:57.858',1,3,1,'{\"textMsg\":{\"content\":\"hello\"}}'),(13,'2025-01-03 21:32:10.739','2025-01-03 21:32:10.739',1,3,1,'{\"textMsg\":{\"content\":\"hello\"}}'),(14,'2025-01-03 21:36:16.598','2025-01-03 21:36:16.598',1,3,1,'{\"textMsg\":{\"content\":\"吃饭了嘛\"}}'),(15,'2025-01-04 00:22:39.612','2025-01-04 00:22:39.612',1,3,1,'{\"textMsg\":{\"content\":\"吃饭了嘛\"}}'),(16,'2025-01-04 00:22:45.696','2025-01-04 00:22:45.696',1,3,1,'{\"textMsg\":{\"content\":\"吃饭了嘛\"}}'),(17,'2025-01-04 14:57:32.115','2025-01-04 14:57:32.115',3,1,1,'{\"textMsg\":{\"content\":\"吃了\"}}');
/*!40000 ALTER TABLE `chats` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `collects`
--

DROP TABLE IF EXISTS `collects`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `collects` (
                            `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                            `created_at` datetime(3) DEFAULT NULL,
                            `updated_at` datetime(3) DEFAULT NULL,
                            `title` varchar(32) DEFAULT NULL,
                            `abstract` varchar(256) DEFAULT NULL,
                            `cover` varchar(256) DEFAULT NULL,
                            `article_count` bigint(20) DEFAULT NULL,
                            `user_id` bigint(20) unsigned NOT NULL,
                            `is_default` tinyint(1) DEFAULT NULL,
                            PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `collects`
--

LOCK TABLES `collects` WRITE;
/*!40000 ALTER TABLE `collects` DISABLE KEYS */;
INSERT INTO `collects` VALUES (5,'2024-12-26 17:15:30.325','2024-12-26 17:34:03.422','go','入门','',NULL,1,0),(6,'2024-12-26 17:25:10.428','2024-12-26 17:25:10.428','python','python学习','',NULL,1,0),(7,'2024-12-28 13:18:08.455','2024-12-29 18:00:29.703','默认收藏夹','','',NULL,1,1);
/*!40000 ALTER TABLE `collects` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `comment_diggs`
--

DROP TABLE IF EXISTS `comment_diggs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `comment_diggs` (
                                 `user_id` bigint(20) unsigned DEFAULT NULL,
                                 `comment_id` bigint(20) unsigned DEFAULT NULL,
                                 `created_at` datetime(3) DEFAULT NULL,
                                 `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                 `updated_at` datetime(3) DEFAULT NULL,
                                 PRIMARY KEY (`id`),
                                 UNIQUE KEY `idx_name` (`user_id`,`comment_id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `comment_diggs`
--

LOCK TABLES `comment_diggs` WRITE;
/*!40000 ALTER TABLE `comment_diggs` DISABLE KEYS */;
INSERT INTO `comment_diggs` VALUES (1,9,'2024-12-29 17:53:09.616',1,NULL),(2,9,'2024-12-30 00:20:40.366',4,NULL),(2,19,'2024-12-30 00:25:22.972',5,'2024-12-30 00:25:22.972');
/*!40000 ALTER TABLE `comment_diggs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `comments`
--

DROP TABLE IF EXISTS `comments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `comments` (
                            `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                            `created_at` datetime(3) DEFAULT NULL,
                            `updated_at` datetime(3) DEFAULT NULL,
                            `content` varchar(256) DEFAULT NULL,
                            `user_id` bigint(20) unsigned DEFAULT NULL,
                            `article_id` bigint(20) unsigned DEFAULT NULL,
                            `parent_id` bigint(20) unsigned DEFAULT NULL,
                            `root_parent_id` bigint(20) unsigned DEFAULT NULL,
                            `digg_count` bigint(20) DEFAULT NULL,
                            `apply_count` bigint(20) DEFAULT NULL,
                            PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=23 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `comments`
--

LOCK TABLES `comments` WRITE;
/*!40000 ALTER TABLE `comments` DISABLE KEYS */;
INSERT INTO `comments` VALUES (9,'2024-12-26 22:16:39.291','2024-12-26 22:16:39.291','1',1,1,NULL,NULL,0,NULL),(12,'2024-12-27 11:13:23.000','2024-12-27 11:13:41.000','ewrwer',2,1,NULL,NULL,NULL,NULL),(13,NULL,NULL,'fsdfsdsd',1,2,NULL,NULL,NULL,NULL),(16,'2024-12-27 15:37:45.385','2024-12-27 15:37:45.385','erewewrr',1,8,NULL,NULL,0,NULL),(17,'2024-12-27 15:38:50.571','2024-12-27 15:38:50.571','erewewrr',1,8,NULL,NULL,0,NULL),(18,'2024-12-29 16:59:09.317','2024-12-29 16:59:09.317','dddd',1,1,NULL,NULL,0,0),(19,'2024-12-29 17:21:42.171','2024-12-29 17:21:42.171','18子评论',1,1,18,18,0,0),(20,'2024-12-30 00:25:15.001','2024-12-30 00:25:15.001','19子评论',2,1,19,18,0,0),(21,'2024-12-30 09:31:27.937','2024-12-30 09:31:27.937','dddd',2,1,NULL,NULL,0,0),(22,'2024-12-30 09:31:38.413','2024-12-30 09:31:38.413','dddd21',2,1,21,21,0,0);
/*!40000 ALTER TABLE `comments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `global_notifications`
--

DROP TABLE IF EXISTS `global_notifications`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `global_notifications` (
                                        `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                        `created_at` datetime(3) DEFAULT NULL,
                                        `updated_at` datetime(3) DEFAULT NULL,
                                        `title` varchar(32) DEFAULT NULL,
                                        `icon` varchar(256) DEFAULT NULL,
                                        `content` varchar(64) DEFAULT NULL,
                                        `href` varchar(256) DEFAULT NULL,
                                        PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `global_notifications`
--

LOCK TABLES `global_notifications` WRITE;
/*!40000 ALTER TABLE `global_notifications` DISABLE KEYS */;
INSERT INTO `global_notifications` VALUES (3,'2024-12-30 22:34:38.751','2024-12-30 22:34:38.751','f\'f\'f\'f','','C大大单独','www.baidu.com'),(4,'2024-12-30 22:35:51.545','2024-12-30 22:35:51.545','f\'f\'ddd\'f','','C大大单独','www.baidu.com'),(5,'2024-12-30 22:36:13.112','2024-12-30 22:36:13.112','fssS','','C大大单独','www.baidu.com');
/*!40000 ALTER TABLE `global_notifications` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `images`
--

DROP TABLE IF EXISTS `images`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `images` (
                          `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                          `created_at` datetime(3) DEFAULT NULL,
                          `updated_at` datetime(3) DEFAULT NULL,
                          `filename` varchar(64) DEFAULT NULL,
                          `path` varchar(256) DEFAULT NULL,
                          `size` bigint(20) DEFAULT NULL,
                          `hash` varchar(32) DEFAULT NULL,
                          PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `images`
--

LOCK TABLES `images` WRITE;
/*!40000 ALTER TABLE `images` DISABLE KEYS */;
/*!40000 ALTER TABLE `images` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `logs`
--

DROP TABLE IF EXISTS `logs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `logs` (
                        `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                        `created_at` datetime(3) DEFAULT NULL,
                        `updated_at` datetime(3) DEFAULT NULL,
                        `log_type` tinyint(4) DEFAULT NULL,
                        `title` varchar(64) DEFAULT NULL,
                        `content` longtext,
                        `level` tinyint(4) DEFAULT NULL,
                        `user_id` bigint(20) unsigned DEFAULT NULL,
                        `ip` varchar(32) DEFAULT NULL,
                        `addr` varchar(64) DEFAULT NULL,
                        `is_read` tinyint(1) DEFAULT NULL,
                        `login_status` tinyint(1) DEFAULT NULL,
                        `username` varchar(32) DEFAULT NULL,
                        `password` varchar(32) DEFAULT NULL,
                        `login_type` tinyint(4) DEFAULT NULL,
                        `service_name` varchar(32) DEFAULT NULL,
                        PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `logs`
--

LOCK TABLES `logs` WRITE;
/*!40000 ALTER TABLE `logs` DISABLE KEYS */;
/*!40000 ALTER TABLE `logs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `messages`
--

DROP TABLE IF EXISTS `messages`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `messages` (
                            `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                            `created_at` datetime(3) DEFAULT NULL,
                            `updated_at` datetime(3) DEFAULT NULL,
                            `type` tinyint(4) DEFAULT NULL,
                            `rev_user_id` bigint(20) unsigned DEFAULT NULL,
                            `action_user_id` bigint(20) unsigned DEFAULT NULL,
                            `action_user_nickname` longtext,
                            `action_user_avatar` longtext,
                            `title` longtext,
                            `content` longtext,
                            `article_id` bigint(20) unsigned DEFAULT NULL,
                            `article_title` longtext,
                            `comment_id` bigint(20) unsigned DEFAULT NULL,
                            `link_title` longtext,
                            `link_href` longtext,
                            `is_read` tinyint(1) DEFAULT NULL,
                            PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=19 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `messages`
--

LOCK TABLES `messages` WRITE;
/*!40000 ALTER TABLE `messages` DISABLE KEYS */;
INSERT INTO `messages` VALUES (1,'2024-12-29 16:59:09.332','2024-12-30 10:22:33.012',1,1,1,'用户99087','','','jllhhk',1,'dasdsa444444a',18,'','',1),(2,'2024-12-29 17:21:42.185','2024-12-29 17:21:42.185',2,1,1,'用户99087','','','jllhhk',1,'dasdsa444444a',19,'','',0),(3,'2024-12-29 17:21:42.195','2024-12-29 17:21:42.195',1,1,1,'用户99087','','','jllhhk',1,'dasdsa444444a',19,'','',0),(11,'2024-12-30 00:25:15.018','2024-12-30 00:25:15.018',2,1,2,'用户28801','','','jllhhk',1,'dasdsa444444a',20,'','',0),(12,'2024-12-30 00:25:15.035','2024-12-30 00:25:15.035',1,1,2,'用户28801','','','jllhhk',1,'dasdsa444444a',20,'','',0),(13,'2024-12-30 00:25:15.040','2024-12-30 00:25:15.040',1,1,2,'用户28801','','','jllhhk',1,'dasdsa444444a',20,'','',0),(15,'2024-12-30 09:31:28.005','2024-12-30 09:31:28.005',2,1,2,'用户28801','','','jllhhk',1,'dasdsa444444a',21,'','',0),(17,'2024-12-30 09:31:38.434','2024-12-30 10:20:46.177',1,2,2,'用户28801','','','jllhhk',1,'dasdsa444444a',22,'','',1),(18,'2024-12-30 10:45:11.845','2024-12-30 10:45:11.845',3,1,1,'用户99087','','','',1,'dasdsa444444a',0,'','',0);
/*!40000 ALTER TABLE `messages` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `text_models`
--

DROP TABLE IF EXISTS `text_models`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `text_models` (
                               `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                               `created_at` datetime(3) DEFAULT NULL,
                               `updated_at` datetime(3) DEFAULT NULL,
                               `article_id` bigint(20) unsigned DEFAULT NULL,
                               `head` longtext,
                               `body` longtext,
                               PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `text_models`
--

LOCK TABLES `text_models` WRITE;
/*!40000 ALTER TABLE `text_models` DISABLE KEYS */;
INSERT INTO `text_models` VALUES (13,'2025-01-06 16:00:21.516','2025-01-06 16:00:21.516',10,'哈德基督教','jllhhk');
/*!40000 ALTER TABLE `text_models` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_article_collects`
--

DROP TABLE IF EXISTS `user_article_collects`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_article_collects` (
                                         `user_id` bigint(20) unsigned DEFAULT NULL,
                                         `article_id` bigint(20) unsigned DEFAULT NULL,
                                         `collect_id` bigint(20) unsigned DEFAULT NULL,
                                         `created_at` datetime(3) DEFAULT NULL,
                                         `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                         `updated_at` datetime(3) DEFAULT NULL,
                                         PRIMARY KEY (`id`),
                                         UNIQUE KEY `idx_name` (`user_id`,`article_id`,`collect_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_article_collects`
--

LOCK TABLES `user_article_collects` WRITE;
/*!40000 ALTER TABLE `user_article_collects` DISABLE KEYS */;
/*!40000 ALTER TABLE `user_article_collects` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_article_watch_histories`
--

DROP TABLE IF EXISTS `user_article_watch_histories`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_article_watch_histories` (
                                                `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                                `created_at` datetime(3) DEFAULT NULL,
                                                `updated_at` datetime(3) DEFAULT NULL,
                                                `user_id` bigint(20) unsigned DEFAULT NULL,
                                                `article_id` bigint(20) unsigned DEFAULT NULL,
                                                PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_article_watch_histories`
--

LOCK TABLES `user_article_watch_histories` WRITE;
/*!40000 ALTER TABLE `user_article_watch_histories` DISABLE KEYS */;
INSERT INTO `user_article_watch_histories` VALUES (1,'2025-01-06 09:44:15.609','2025-01-06 09:44:15.609',1,2);
/*!40000 ALTER TABLE `user_article_watch_histories` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_chat_actions`
--

DROP TABLE IF EXISTS `user_chat_actions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_chat_actions` (
                                     `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                     `created_at` datetime(3) DEFAULT NULL,
                                     `updated_at` datetime(3) DEFAULT NULL,
                                     `user_id` bigint(20) unsigned DEFAULT NULL,
                                     `chat_id` bigint(20) unsigned DEFAULT NULL,
                                     `is_read` tinyint(1) DEFAULT NULL,
                                     `is_delete` tinyint(1) DEFAULT NULL,
                                     PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=11 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_chat_actions`
--

LOCK TABLES `user_chat_actions` WRITE;
/*!40000 ALTER TABLE `user_chat_actions` DISABLE KEYS */;
INSERT INTO `user_chat_actions` VALUES (1,NULL,NULL,1,7,NULL,1),(2,NULL,NULL,1,3,NULL,1),(3,'2025-01-02 23:11:12.560','2025-01-02 23:11:12.560',1,2,0,1),(4,'2025-01-02 23:45:30.458','2025-01-02 23:45:30.458',1,1,0,1),(5,'2025-01-02 23:49:00.893','2025-01-02 23:49:00.893',1,8,0,1),(6,'2025-01-02 23:49:00.893','2025-01-02 23:49:00.893',1,9,0,1),(7,'2025-01-03 10:25:21.228','2025-01-03 10:25:21.228',1,10,0,1),(8,'2025-01-03 10:25:21.228','2025-01-03 10:25:21.228',1,11,0,1),(9,'2025-01-03 10:58:04.287','2025-01-03 10:58:04.287',1,5,1,0),(10,'2025-01-04 14:59:07.125','2025-01-04 14:59:07.125',1,17,1,0);
/*!40000 ALTER TABLE `user_chat_actions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_confs`
--

DROP TABLE IF EXISTS `user_confs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_confs` (
                              `user_id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                              `like_tags` longtext,
                              `update_username_date` datetime(3) DEFAULT NULL,
                              `public_collect` tinyint(1) DEFAULT NULL,
                              `public_follow` tinyint(1) DEFAULT NULL,
                              `public_fans` tinyint(1) DEFAULT NULL,
                              `home_style_id` bigint(20) unsigned DEFAULT NULL,
                              PRIMARY KEY (`user_id`),
                              UNIQUE KEY `uni_user_confs_user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_confs`
--

LOCK TABLES `user_confs` WRITE;
/*!40000 ALTER TABLE `user_confs` DISABLE KEYS */;
INSERT INTO `user_confs` VALUES (1,NULL,NULL,0,1,1,0),(2,NULL,NULL,0,0,1,0),(8,NULL,NULL,0,0,0,0);
/*!40000 ALTER TABLE `user_confs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_focus`
--

DROP TABLE IF EXISTS `user_focus`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_focus` (
                              `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                              `created_at` datetime(3) DEFAULT NULL,
                              `updated_at` datetime(3) DEFAULT NULL,
                              `user_id` bigint(20) unsigned DEFAULT NULL,
                              `focus_user_id` bigint(20) unsigned DEFAULT NULL,
                              PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_focus`
--

LOCK TABLES `user_focus` WRITE;
/*!40000 ALTER TABLE `user_focus` DISABLE KEYS */;
INSERT INTO `user_focus` VALUES (1,'2024-12-30 23:19:05.525','2024-12-30 23:19:05.525',1,2),(3,NULL,NULL,2,1),(4,NULL,NULL,1,4),(5,NULL,NULL,3,1);
/*!40000 ALTER TABLE `user_focus` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_global_notifications`
--

DROP TABLE IF EXISTS `user_global_notifications`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_global_notifications` (
                                             `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                             `created_at` datetime(3) DEFAULT NULL,
                                             `updated_at` datetime(3) DEFAULT NULL,
                                             `notification_id` bigint(20) unsigned DEFAULT NULL,
                                             `user_id` bigint(20) unsigned DEFAULT NULL,
                                             `is_read` tinyint(1) DEFAULT NULL,
                                             `is_delete` tinyint(1) DEFAULT NULL,
                                             PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_global_notifications`
--

LOCK TABLES `user_global_notifications` WRITE;
/*!40000 ALTER TABLE `user_global_notifications` DISABLE KEYS */;
INSERT INTO `user_global_notifications` VALUES (3,'2024-12-30 17:12:41.969','2024-12-30 17:18:15.501',1,1,1,1);
/*!40000 ALTER TABLE `user_global_notifications` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_logins`
--

DROP TABLE IF EXISTS `user_logins`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_logins` (
                               `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                               `created_at` datetime(3) DEFAULT NULL,
                               `updated_at` datetime(3) DEFAULT NULL,
                               `user_id` bigint(20) unsigned DEFAULT NULL,
                               `ip` varchar(32) DEFAULT NULL,
                               `addr` varchar(64) DEFAULT NULL,
                               `ua` varchar(128) DEFAULT NULL,
                               PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=21 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_logins`
--

LOCK TABLES `user_logins` WRITE;
/*!40000 ALTER TABLE `user_logins` DISABLE KEYS */;
INSERT INTO `user_logins` VALUES (1,'2024-12-23 22:25:14.511','2024-12-23 22:25:14.511',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(2,'2024-12-24 16:15:02.292','2024-12-24 16:15:02.292',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(3,'2024-12-29 23:23:55.454','2024-12-29 23:23:55.454',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(4,'2024-12-30 00:20:11.324','2024-12-30 00:20:11.324',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(5,'2024-12-30 00:20:27.430','2024-12-30 00:20:27.430',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(6,'2024-12-30 09:29:00.295','2024-12-30 09:29:00.295',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(7,'2024-12-30 09:30:22.391','2024-12-30 09:30:22.391',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(8,'2024-12-30 10:15:23.421','2024-12-30 10:15:23.421',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(9,'2024-12-30 10:21:33.654','2024-12-30 10:21:33.654',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(10,'2024-12-31 10:02:48.314','2024-12-31 10:02:48.314',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(11,'2024-12-31 15:40:21.592','2024-12-31 15:40:21.592',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(12,'2025-01-01 15:37:01.917','2025-01-01 15:37:01.917',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(13,'2025-01-01 16:05:55.245','2025-01-01 16:05:55.245',2,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(14,'2025-01-01 16:22:30.841','2025-01-01 16:22:30.841',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(15,'2025-01-03 10:58:59.724','2025-01-03 10:58:59.724',3,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(16,'2025-01-03 16:16:44.373','2025-01-03 16:16:44.373',3,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(17,'2025-01-03 16:17:55.576','2025-01-03 16:17:55.576',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(18,'2025-01-04 14:58:12.501','2025-01-04 14:58:12.501',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(19,'2025-01-05 11:37:28.846','2025-01-05 11:37:28.846',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)'),(20,'2025-01-08 10:05:56.142','2025-01-08 10:05:56.142',1,'127.0.0.1','内网','Apifox/1.0.0 (https://apifox.com)');
/*!40000 ALTER TABLE `user_logins` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_message_confs`
--

DROP TABLE IF EXISTS `user_message_confs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_message_confs` (
                                      `user_id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                                      `public_comment_message` tinyint(1) DEFAULT NULL,
                                      `public_digg_message` tinyint(1) DEFAULT NULL,
                                      `public_private_chat` tinyint(1) DEFAULT NULL,
                                      PRIMARY KEY (`user_id`),
                                      UNIQUE KEY `uni_user_message_confs_user_id` (`user_id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_message_confs`
--

LOCK TABLES `user_message_confs` WRITE;
/*!40000 ALTER TABLE `user_message_confs` DISABLE KEYS */;
INSERT INTO `user_message_confs` VALUES (2,0,1,1);
/*!40000 ALTER TABLE `user_message_confs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `user_top_articles`
--

DROP TABLE IF EXISTS `user_top_articles`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `user_top_articles` (
                                     `user_id` bigint(20) unsigned DEFAULT NULL,
                                     `article_id` bigint(20) unsigned DEFAULT NULL,
                                     `created_at` datetime(3) DEFAULT NULL,
                                     UNIQUE KEY `idx_name` (`user_id`,`article_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `user_top_articles`
--

LOCK TABLES `user_top_articles` WRITE;
/*!40000 ALTER TABLE `user_top_articles` DISABLE KEYS */;
INSERT INTO `user_top_articles` VALUES (1,2,'2025-01-05 15:23:45.000');
/*!40000 ALTER TABLE `user_top_articles` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `users`
--

DROP TABLE IF EXISTS `users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8 */;
CREATE TABLE `users` (
                         `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
                         `created_at` datetime(3) DEFAULT NULL,
                         `updated_at` datetime(3) DEFAULT NULL,
                         `username` varchar(32) DEFAULT NULL,
                         `nickname` varchar(32) DEFAULT NULL,
                         `password` varchar(64) DEFAULT NULL,
                         `abstract` varchar(256) DEFAULT NULL,
                         `avatar` varchar(256) DEFAULT NULL,
                         `email` varchar(256) DEFAULT NULL,
                         `open_id` varchar(64) DEFAULT NULL,
                         `register_source` tinyint(4) DEFAULT NULL,
                         `role` tinyint(4) DEFAULT NULL,
                         `ip` varchar(32) DEFAULT NULL,
                         `addr` varchar(256) DEFAULT NULL,
                         PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `users`
--

LOCK TABLES `users` WRITE;
/*!40000 ALTER TABLE `users` DISABLE KEYS */;
INSERT INTO `users` VALUES (1,'2024-12-20 21:12:11.570','2024-12-20 21:12:11.570','lanjun','lanjun','$2a$10$8HLcrSeTWfjZlTvBBcdwL.JSaNBejBu9TlLqRgULkqxDo.s1a8j1W','','https://ts2.cn.mm.bing.net/th?id=OIP-C.IUtBcNuhKeNJrOkJUnUPBAAAAA&w=250&h=250&c=8&rs=1&qlt=90&o=6&dpr=1.5&pid=3.1&rm=2','','',3,1,'',''),(2,'2024-12-29 23:23:32.372','2024-12-29 23:23:32.372','zhangsan','用户28801','$2a$10$yKul8luEzoOC0HxoEmCY6.bDDmWWRMsrA8jIWAmsyUubVgrtinj5.','','','','',3,1,'',''),(3,'2025-01-02 10:13:12.000','2025-01-02 10:13:13.000','jin','jing','$2a$10$yKul8luEzoOC0HxoEmCY6.bDDmWWRMsrA8jIWAmsyUubVgrtinj5.',NULL,'https://ts4.cn.mm.bing.net/th?id=OIP-C.Uoz1-5uTFTJ7s8fymTUhYgAAAA&w=250&h=250&c=8&rs=1&qlt=90&o=6&dpr=1.5&pid=3.1&rm=2',NULL,NULL,3,2,NULL,NULL);
/*!40000 ALTER TABLE `users` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;