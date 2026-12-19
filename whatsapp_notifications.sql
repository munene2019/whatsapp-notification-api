-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1:3307
-- Generation Time: Dec 19, 2026 at 08:58 PM
-- Server version: 10.4.32-MariaDB
-- PHP Version: 8.0.30

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `whatsapp_notifications`
--

-- --------------------------------------------------------

--
-- Table structure for table `incoming_messages`
--

CREATE TABLE `incoming_messages` (
  `id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `whatsapp_account_id` bigint(20) NOT NULL,
  `phone_number_id` varchar(100) NOT NULL,
  `sender_phone` varchar(30) NOT NULL,
  `provider_message_id` varchar(255) NOT NULL,
  `message_type` varchar(30) NOT NULL,
  `message_content` longtext DEFAULT NULL,
  `media_id` varchar(255) DEFAULT NULL,
  `media_mime_type` varchar(100) DEFAULT NULL,
  `received_at` datetime(6) NOT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `incoming_messages`
--

INSERT INTO `incoming_messages` (`id`, `merchant_id`, `whatsapp_account_id`, `phone_number_id`, `sender_phone`, `provider_message_id`, `message_type`, `message_content`, `media_id`, `media_mime_type`, `received_at`, `created_at`) VALUES
(1, 1, 1, '1478742568651190', '254712622099', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAEhggQUM5NTY4NTQzQTBCNTM4MkExMDg5RDNDRDZFOUU5MTMA', 'text', 'Hello', NULL, NULL, '2026-12-12 17:22:05.000000', '2026-12-12 20:22:06.796358');

-- --------------------------------------------------------

--
-- Table structure for table `merchants`
--

CREATE TABLE `merchants` (
  `id` bigint(20) NOT NULL,
  `business_name` varchar(255) NOT NULL,
  `email` varchar(255) DEFAULT NULL,
  `api_key_hash` char(64) DEFAULT NULL,
  `status` varchar(30) NOT NULL DEFAULT 'active',
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `merchants`
--

INSERT INTO `merchants` (`id`, `business_name`, `email`, `api_key_hash`, `status`, `created_at`, `updated_at`) VALUES
(1, 'ABC Company', 'admin@abc.co.ke', '36dda45d94c26d35d057d4444ca3b5516632f1244681661056ed68500e3925c1', 'active', '2026-11-18 20:59:10.858584', '2026-12-16 18:30:34.365744'),
(6, 'ABC Company1', 'admin1@abc.co.ke', '988e832906b01b11338712a8f988f00c70235b557ff42aa9a708fb123490f7fd', 'active', '2026-12-03 12:09:02.332412', '2026-12-16 18:30:34.371533');

-- --------------------------------------------------------

--
-- Table structure for table `message_history`
--

CREATE TABLE `message_history` (
  `id` bigint(20) NOT NULL,
  `recipient` varchar(20) NOT NULL,
  `template_name` varchar(255) DEFAULT NULL,
  `language_code` varchar(20) DEFAULT NULL,
  `message_type` varchar(30) NOT NULL,
  `delivery_mode` varchar(20) NOT NULL,
  `payload` longtext DEFAULT NULL,
  `scheduled_message_id` bigint(20) DEFAULT NULL,
  `scheduled_at` datetime(6) DEFAULT NULL,
  `submitted_at` datetime(6) DEFAULT NULL,
  `sent_at` datetime(6) DEFAULT NULL,
  `delivered_at` datetime(6) DEFAULT NULL,
  `read_at` datetime(6) DEFAULT NULL,
  `provider_message_id` varchar(255) DEFAULT NULL,
  `status` varchar(30) NOT NULL DEFAULT 'pending',
  `error_message` text DEFAULT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6),
  `whatsapp_account_id` bigint(20) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `message_history`
--

INSERT INTO `message_history` (`id`, `recipient`, `template_name`, `language_code`, `message_type`, `delivery_mode`, `payload`, `scheduled_message_id`, `scheduled_at`, `submitted_at`, `sent_at`, `delivered_at`, `read_at`, `provider_message_id`, `status`, `error_message`, `created_at`, `updated_at`, `whatsapp_account_id`) VALUES
(1, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 1, '2026-11-15 15:58:28.000000', '2026-11-15 15:58:29.788716', '2026-11-15 15:58:31.000000', '2026-11-15 15:58:31.000000', '2026-11-15 16:31:35.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQTFGNTZCQzAzOEM4RTBDRjQ5AA==', 'delivered', NULL, '2026-11-15 18:56:36.046062', '2026-11-15 19:31:36.158703', NULL),
(2, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"ALy_chqYjd7zsteNFDRJU0O\"}}', '2026-11-15 19:00:33.915129', '2026-11-15 19:00:34.635994', NULL),
(3, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AICYq7sgQJKESwCHK1Crlcy\"}}', '2026-11-15 19:00:53.012810', '2026-11-15 19:00:53.260793', NULL),
(4, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-11-15 16:02:05.903135', '2026-11-15 16:02:07.000000', '2026-11-15 16:02:07.000000', '2026-11-15 16:31:35.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSN0M1MjlCMzdDRjZBNUMzMzk0AA==', 'delivered', NULL, '2026-11-15 19:02:04.224221', '2026-11-15 19:31:36.158493', NULL),
(5, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-11-15 16:02:28.459802', '2026-11-15 16:02:29.000000', '2026-11-15 16:02:30.000000', '2026-11-15 16:31:35.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSN0Q5RDVEQzMyRUNCMzE5MzEyAA==', 'delivered', NULL, '2026-11-15 19:02:27.158967', '2026-11-15 19:31:36.151495', NULL),
(6, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AbOlvb8siIwefASdc3FweYr\"}}', '2026-12-11 22:01:37.099422', '2026-12-11 22:01:38.414468', 1),
(7, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AeHOTHDAfMstAw4Lp3nTEb9\"}}', '2026-12-11 22:04:34.237990', '2026-12-11 22:04:34.988278', 1),
(8, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"Aq_oFLVMRIyg_b9dbKaD0UW\"}}', '2026-12-11 22:06:19.643611', '2026-12-11 22:06:20.726853', 1),
(9, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AxbQgdpb-_peSD9VYhXD3PP\"}}', '2026-12-11 22:06:24.712943', '2026-12-11 22:06:25.070628', 1),
(10, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-12-11 19:22:39.916402', NULL, NULL, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRUIwRURENTlDMjk0RjBDOTg4AA==', 'accepted', NULL, '2026-12-11 22:22:36.900731', '2026-12-11 22:22:39.916402', 1),
(11, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"ARiBCFgRVNJL3KjyfPw8hmI\"}}', '2026-12-12 12:18:46.473659', '2026-12-12 12:18:47.158960', 1),
(12, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"A9ILgomqNkYnbXVnwNc1g-b\"}}', '2026-12-12 12:18:57.817242', '2026-12-12 12:18:58.044287', 1),
(13, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AmiFhiOrnUIfSTHatBfab_l\"}}', '2026-12-12 12:20:22.256050', '2026-12-12 12:20:22.573840', 1),
(14, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AMVSZsn0_DwmoaZS35e3nE_\"}}', '2026-12-12 12:20:26.234283', '2026-12-12 12:20:26.476239', 1),
(15, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 401: {\"error\":{\"message\":\"Authentication Error\",\"code\":190,\"type\":\"OAuthException\",\"fbtrace_id\":\"AVkcFcr1CdfhrncPb-s80F0\"}}', '2026-12-12 12:21:21.197412', '2026-12-12 12:21:21.877631', 1),
(16, '254712622099', 'hello_world', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-12-12 09:22:46.848768', '2026-12-12 09:23:37.000000', '2026-12-12 09:23:38.000000', '2026-12-12 09:23:39.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSN0RDRDQ1MDY3RkNFODc3N0RDAA==', 'delivered', NULL, '2026-12-12 12:22:45.560558', '2026-12-12 12:23:41.117597', 1),
(17, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 2, '2026-12-13 15:50:10.000000', NULL, NULL, NULL, NULL, NULL, 'cancelled', NULL, '2026-12-12 12:34:10.105004', '2026-12-12 12:51:24.546366', 1),
(18, '254719178125', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 3, '2026-12-13 15:50:10.000000', NULL, NULL, NULL, NULL, NULL, 'cancelled', NULL, '2026-12-12 12:34:10.114018', '2026-12-12 13:09:38.202332', 1),
(19, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 4, '2026-12-12 09:36:55.000000', '2026-12-12 09:36:58.808737', '2026-12-12 09:37:48.000000', '2026-12-12 09:37:49.000000', '2026-12-12 16:28:10.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSOUUxN0RGNjMzOTU5Qzg1MzAyAA==', 'delivered', NULL, '2026-12-12 12:35:12.169081', '2026-12-12 19:28:11.679905', 1),
(20, '254719178125', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 5, '2026-12-12 09:36:55.000000', '2026-12-12 09:36:59.427770', '2026-12-12 09:37:51.000000', '2026-12-12 09:37:52.000000', NULL, 'wamid.HBgMMjU0NzE5MTc4MTI1FQIAERgSNjMxQzg4M0U1QkU4OTBBOEYyAA==', 'delivered', NULL, '2026-12-12 12:35:12.170368', '2026-12-12 12:37:53.666630', 1),
(21, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 6, '2026-12-12 09:48:00.000000', '2026-12-12 09:48:03.753869', '2026-12-12 09:48:54.000000', '2026-12-12 09:48:56.000000', '2026-12-12 16:28:10.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRDQ2RjREOERCMTAwRENBQzY5AA==', 'delivered', NULL, '2026-12-12 12:46:16.074502', '2026-12-12 19:28:11.645447', 1),
(22, '254712622099', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#132000) Number of parameters does not match the expected number of params\",\"code\":132000,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"body: number of localizable_params (0) does not match the expected number of params (3)\"},\"fbtrace_id\":\"A3TB4kjQ90KX0SUww0AtXrJ\"}}', '2026-12-12 19:21:06.039548', '2026-12-12 19:21:07.147598', 1),
(23, '254712622099', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, '2026-12-12 16:27:16.072060', '2026-12-12 16:28:07.000000', '2026-12-12 16:28:07.000000', '2026-12-12 16:28:10.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNjE1MkM3RDg3RUUxRDFGOEZGAA==', 'delivered', NULL, '2026-12-12 19:27:15.088518', '2026-12-12 19:28:11.349351', 1),
(24, '254719178125', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, '2026-12-12 16:28:57.089840', '2026-12-12 16:29:48.000000', '2026-12-12 16:29:51.000000', NULL, 'wamid.HBgMMjU0NzE5MTc4MTI1FQIAERgSNTY0RDhFQTMzNUVDQ0RGMkNDAA==', 'delivered', NULL, '2026-12-12 19:28:55.451384', '2026-12-12 19:29:51.944404', 1),
(25, '254712622099', 'jaspers_market_image_cta_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_image_cta_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"header\",\"parameters\":[{\"type\":\"image\",\"text\":\"\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#100) Invalid parameter\",\"code\":100,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"Parameter \'image\' is mandatory for component parameter type \'image\'\"},\"fbtrace_id\":\"AfsCNtwRUOZ9elfD05OsS-i\"}}', '2026-12-12 19:30:09.802444', '2026-12-12 19:30:11.322094', 1),
(26, '254712622099', 'jaspers_market_image_cta_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_image_cta_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"header\",\"parameters\":[{\"type\":\"image\",\"image\":{\"link\":\"https://upload.wikimedia.org/wikipedia/commons/3/3a/Cat03.jpg\"}}]}]}}', NULL, NULL, '2026-12-12 16:32:43.012635', '2026-12-12 16:33:34.000000', '2026-12-12 16:33:35.000000', '2026-12-12 16:33:40.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNEMyNzRDQzM5M0QyQUU0MEM0AA==', 'delivered', NULL, '2026-12-12 19:32:41.923224', '2026-12-12 19:33:40.966165', 1),
(27, '254712622099', 'jaspers_market_image_cta_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_image_cta_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"header\",\"parameters\":[{\"type\":\"image\",\"image\":{\"link\":\"https://upload.wikimedia.org/wikipedia/commons/3/3a/Cat03.jpg\"}}]}]}}', NULL, NULL, '2026-12-12 16:34:18.503967', '2026-12-12 16:35:09.000000', '2026-12-12 16:35:10.000000', '2026-12-12 16:38:14.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRTdGM0UxM0QzREIwRDlEMkZEAA==', 'delivered', NULL, '2026-12-12 19:34:17.460389', '2026-12-12 19:38:15.427995', 1),
(28, '254719178125', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, '2026-12-12 16:44:46.175883', '2026-12-12 16:45:37.000000', '2026-12-12 16:45:37.000000', NULL, 'wamid.HBgMMjU0NzE5MTc4MTI1FQIAERgSQjczRjEzM0M5NDc4RjFEMTRBAA==', 'delivered', NULL, '2026-12-12 19:44:45.467656', '2026-12-12 19:45:38.147962', 1),
(29, '254712622099', 'jaspers_market_media_carousel_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_media_carousel_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"carousel\",\"cards\":[{\"card_index\":0,\"components\":[{\"type\":\"header\",\"parameters\":[{\"type\":\"image\",\"image\":{\"link\":\"https://upload.wikimedia.org/wikipedia/commons/3/3a/Cat03.jpg\"}}]}]},{\"card_index\":1,\"components\":[{\"type\":\"header\",\"parameters\":[{\"type\":\"image\",\"image\":{\"link\":\"https://upload.wikimedia.org/wikipedia/commons/3/3a/Cat03.jpg\"}}]}]}]}]}}', NULL, NULL, '2026-12-12 16:50:04.169004', '2026-12-12 16:50:56.000000', '2026-12-12 16:50:58.000000', '2026-12-12 16:51:08.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQjlCREFGNjRFQzlGODVBMTFGAA==', 'delivered', NULL, '2026-12-12 19:50:03.066929', '2026-12-12 19:51:09.514894', 1),
(30, '254712622099', 'jaspers_market_plain_text_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_plain_text_v1\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-12-12 16:53:00.855315', NULL, NULL, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQTFCQ0M0NkUyRTY5QzY2MjRGAA==', 'failed', 'Code: 131049 - This message was not delivered to maintain healthy ecosystem engagement. - This message was not delivered to maintain healthy ecosystem engagement.', '2026-12-12 19:52:59.872144', '2026-12-12 19:53:52.125727', 1),
(31, '254712622099', 'jaspers_market_plain_text_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_plain_text_v1\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-12-12 16:56:13.767078', NULL, NULL, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNjdDMjlBMUIxOEJDRDRCQ0YyAA==', 'failed', 'Code: 131049 - This message was not delivered to maintain healthy ecosystem engagement. - This message was not delivered to maintain healthy ecosystem engagement.', '2026-12-12 19:56:12.819615', '2026-12-12 19:57:05.193133', 1),
(32, '254712622099', 'jaspers_market_plain_text_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_plain_text_v1\",\"language\":{\"code\":\"en_US\"}}}', NULL, NULL, '2026-12-12 16:56:49.668036', NULL, NULL, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNDQzQjUwRUVBQUE2M0QyQjkzAA==', 'failed', 'Code: 131049 - This message was not delivered to maintain healthy ecosystem engagement. - This message was not delivered to maintain healthy ecosystem engagement.', '2026-12-12 19:56:48.706971', '2026-12-12 19:57:55.607585', 1),
(33, '254719178125', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (jaspers_market_order_confirmation_v1) does not exist in en_US\"},\"fbtrace_id\":\"APbbb_TSl4kX1nheMr82yPK\"}}', '2026-12-17 10:17:18.164463', '2026-12-17 10:17:19.541471', 1),
(34, '254719178125', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (jaspers_market_order_confirmation_v1) does not exist in en_US\"},\"fbtrace_id\":\"ANi-lkJibzLZupd_mbCC4by\"}}', '2026-12-17 22:27:55.023859', '2026-12-17 22:27:56.836978', 1),
(35, '254712622099', 'jaspers_market_image_cta_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_image_cta_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"header\",\"parameters\":[{\"type\":\"image\",\"image\":{\"link\":\"https://upload.wikimedia.org/wikipedia/commons/3/3a/Cat03.jpg\"}}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (jaspers_market_image_cta_v1) does not exist in en_US\"},\"fbtrace_id\":\"AW7M3JlsIQpaAhOIY4_ZV5A\"}}', '2026-12-18 07:19:34.434175', '2026-12-18 07:19:35.520803', 1),
(36, '', '', '', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"\",\"to\":\"\",\"type\":\"\",\"template\":{\"name\":\"\",\"language\":{\"code\":\"\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'invalid phone number: use international format without +, e.g. 254712345678', '2026-12-18 07:20:52.970547', '2026-12-18 07:20:52.975067', 1);

-- --------------------------------------------------------

--
-- Table structure for table `scheduled_messages`
--

CREATE TABLE `scheduled_messages` (
  `id` bigint(20) NOT NULL,
  `recipient` varchar(20) NOT NULL,
  `template_name` varchar(255) NOT NULL,
  `language_code` varchar(20) NOT NULL,
  `payload` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL CHECK (json_valid(`payload`)),
  `scheduled_at` datetime(6) NOT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'pending',
  `attempts` int(11) NOT NULL DEFAULT 0,
  `error_message` text DEFAULT NULL,
  `provider_message_id` varchar(255) DEFAULT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6),
  `whatsapp_account_id` bigint(20) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `scheduled_messages`
--

INSERT INTO `scheduled_messages` (`id`, `recipient`, `template_name`, `language_code`, `payload`, `scheduled_at`, `status`, `attempts`, `error_message`, `provider_message_id`, `created_at`, `updated_at`, `whatsapp_account_id`) VALUES
(1, '254712622099', 'hello_world', 'en_US', '{\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-11-15 15:58:28.000000', 'sent', 1, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQTFGNTZCQzAzOEM4RTBDRjQ5AA==', '2026-11-15 18:56:36.045133', '2026-11-15 18:58:29.788072', NULL),
(2, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-13 15:50:10.000000', 'cancelled', 0, NULL, NULL, '2026-12-12 12:34:10.101507', '2026-12-12 12:51:24.545674', 1),
(3, '254719178125', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-13 15:50:10.000000', 'cancelled', 0, NULL, NULL, '2026-12-12 12:34:10.113683', '2026-12-12 13:09:38.202014', 1),
(4, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-12 09:36:55.000000', 'sent', 1, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSOUUxN0RGNjMzOTU5Qzg1MzAyAA==', '2026-12-12 12:35:12.168196', '2026-12-12 12:36:58.805911', 1),
(5, '254719178125', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-12 09:36:55.000000', 'sent', 1, NULL, 'wamid.HBgMMjU0NzE5MTc4MTI1FQIAERgSNjMxQzg4M0U1QkU4OTBBOEYyAA==', '2026-12-12 12:35:12.169729', '2026-12-12 12:36:59.425543', 1),
(6, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-12 09:48:00.000000', 'sent', 1, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRDQ2RjREOERCMTAwRENBQzY5AA==', '2026-12-12 12:46:16.073809', '2026-12-12 12:48:03.753479', 1);

-- --------------------------------------------------------

--
-- Table structure for table `whatsapp_accounts`
--

CREATE TABLE `whatsapp_accounts` (
  `id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `meta_business_id` varchar(100) DEFAULT NULL,
  `waba_id` varchar(100) NOT NULL,
  `phone_number_id` varchar(100) NOT NULL,
  `display_phone_number` varchar(30) DEFAULT NULL,
  `verified_name` varchar(255) DEFAULT NULL,
  `access_token_encrypted` longtext DEFAULT NULL,
  `token_expires_at` datetime(6) DEFAULT NULL,
  `connection_status` varchar(30) NOT NULL DEFAULT 'pending',
  `connected_at` datetime(6) DEFAULT NULL,
  `disconnected_at` datetime(6) DEFAULT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `whatsapp_accounts`
--

INSERT INTO `whatsapp_accounts` (`id`, `merchant_id`, `meta_business_id`, `waba_id`, `phone_number_id`, `display_phone_number`, `verified_name`, `access_token_encrypted`, `token_expires_at`, `connection_status`, `connected_at`, `disconnected_at`, `created_at`, `updated_at`) VALUES
(1, 1, '1037884682660700', '2800175117110004', '1478742568651190', '+1 555-137-3695', 'Test Number', 'grynYxFIg6WDDsJaKfZHeSPbOQszBx6XMeApYDMel24dilXfumWnXi5S/m2RrtetZA6pS9PObzhkEdwvTMk/Ad3Ql6m9MrSSiFct22h9nMjn6BbcFS7FLELtikgUHsSwR3Z/Z3YsfzlTqHBwftHRFeD4s6Ap/g3ockOD3E5/i89+83nyvthulCvBYSwHDcUEYzh9h+QodigAd98+vgvWs4afhc52ckGAZV46aOJzdLlHV21xQWPKFmRr+5d+H44cvt3zdNRHGvOCKSr0lM67uuHiYgMmZoK490vT5nj97aRy5C9iMv2HoFF+Yy898dayLdn1OTfQaAirh1j4CSS/8RqwrlrebVcAIQ6nRNVqt4lIJtdPnupuShDZ6R+ytqOgUY9/YEHRYsJOXZb3t4E9l4tMKTx8jGuBk16Q9SkVw7mEgD59jrmn56UGrw1kiw3K9qSM4Doyq/HgvqDYUrl9lhWdPWVVuRUqOJ+rgcg/v+yDb9XX9InctXAcZiIjZqBwmrSPB5qzO8rum2BxpcoxbAGOLA7rzTn1esC8M70s2A==', '2027-02-16 05:53:08.042281', 'connected', '2026-12-18 05:53:09.042281', NULL, '2026-12-11 12:16:01.365979', '2026-12-18 08:53:09.045544');

-- --------------------------------------------------------

--
-- Table structure for table `whatsapp_message_templates`
--

CREATE TABLE `whatsapp_message_templates` (
  `id` bigint(20) NOT NULL,
  `whatsapp_account_id` bigint(20) NOT NULL,
  `meta_template_id` varchar(100) DEFAULT NULL,
  `name` varchar(255) NOT NULL,
  `language` varchar(20) NOT NULL,
  `category` varchar(50) NOT NULL,
  `components` longtext NOT NULL,
  `status` varchar(30) NOT NULL DEFAULT 'PENDING',
  `rejection_reason` text DEFAULT NULL,
  `submitted_at` datetime(6) DEFAULT NULL,
  `status_updated_at` datetime(6) DEFAULT NULL,
  `last_synced_at` datetime(6) DEFAULT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `whatsapp_message_templates`
--

INSERT INTO `whatsapp_message_templates` (`id`, `whatsapp_account_id`, `meta_template_id`, `name`, `language`, `category`, `components`, `status`, `rejection_reason`, `submitted_at`, `status_updated_at`, `last_synced_at`, `created_at`, `updated_at`) VALUES
(1, 1, '4602644170056963', 'jaspers_market_media_carousel_v1', 'en_US', 'MARKETING', '[{\"type\":\"BODY\",\"text\":\"Our in-house chefs have prepared some delicious and fresh summer recipes.\"},{\"type\":\"BUTTONS\",\"buttons\":[{\"type\":\"URL\",\"text\":\"Get free delivery\",\"url\":\"https:\\/\\/developers.facebook.com\\/docs\\/whatsapp\\/business-management-api\\/message-templates\\/utility-templates\"}]},{\"type\":\"CAROUSEL\",\"cards\":[{\"components\":[{\"type\":\"HEADER\",\"format\":\"IMAGE\"},{\"type\":\"BODY\",\"text\":\"Simple and Healthy Sheet Pan Dinner to Feed the Whole Family\"},{\"type\":\"BUTTONS\",\"buttons\":[{\"type\":\"URL\",\"text\":\"Get this recipe\",\"url\":\"https:\\/\\/developers.facebook.com\\/docs\\/whatsapp\\/business-management-api\\/message-templates\\/media-card-carousel-templates\"}]}]},{\"components\":[{\"type\":\"HEADER\",\"format\":\"IMAGE\"},{\"type\":\"BODY\",\"text\":\"3 Plant-Powered Salad Bowls to Fuel Your Week\"},{\"type\":\"BUTTONS\",\"buttons\":[{\"type\":\"URL\",\"text\":\"Get this recipe\",\"url\":\"https:\\/\\/developers.facebook.com\\/docs\\/whatsapp\\/business-management-api\\/message-templates\\/media-card-carousel-templates\"}]}]}]}]', 'APPROVED', 'NONE', NULL, NULL, '2026-12-12 16:15:01.011206', '2026-12-12 18:53:43.058150', '2026-12-12 19:15:01.011579'),
(2, 1, '4080926212059530', 'jaspers_market_image_cta_v1', 'en_US', 'MARKETING', '[{\"type\":\"HEADER\",\"format\":\"IMAGE\"},{\"type\":\"BODY\",\"text\":\"Free delivery for all online orders with Jasper\'s Market\"},{\"type\":\"FOOTER\",\"text\":\"developers.facebook.com\"},{\"type\":\"BUTTONS\",\"buttons\":[{\"type\":\"URL\",\"text\":\"Get free delivery\",\"url\":\"https:\\/\\/developers.facebook.com\\/docs\\/whatsapp\\/business-management-api\\/message-templates\\/utility-templates\"}]}]', 'APPROVED', 'NONE', NULL, NULL, '2026-12-12 16:15:01.023386', '2026-12-12 18:53:43.063411', '2026-12-12 19:15:01.024110'),
(3, 1, '2214365342797733', 'hello_world', 'en_US', 'UTILITY', '[{\"type\":\"HEADER\",\"format\":\"TEXT\",\"text\":\"Hello World\"},{\"type\":\"BODY\",\"text\":\"Welcome and congratulations!! This message demonstrates your ability to send a WhatsApp message notification from the Cloud API, hosted by Meta. Thank you for taking the time to test with us.\"},{\"type\":\"FOOTER\",\"text\":\"WhatsApp Business Platform sample message\"}]', 'APPROVED', 'NONE', NULL, NULL, '2026-12-12 16:15:01.028176', '2026-12-12 18:53:43.067210', '2026-12-12 19:15:01.029085'),
(4, 1, '1613344953218021', 'jaspers_market_order_confirmation_v1', 'en_US', 'UTILITY', '[{\"type\":\"HEADER\",\"format\":\"TEXT\",\"text\":\"Order confirmed\"},{\"type\":\"BODY\",\"text\":\"Hi {{1}},\\n\\nThank you for your purchase! Your order number is {{2}}.\\n\\nWe\'ll start getting your farm fresh groceries ready to ship.\\n\\nEstimated delivery:  {{3}}.\\n\\nWe will let you know when your order ships.\"},{\"type\":\"FOOTER\",\"text\":\"developers.facebook.com\"},{\"type\":\"BUTTONS\",\"buttons\":[{\"type\":\"URL\",\"text\":\"Visit order details\",\"url\":\"https:\\/\\/developers.facebook.com\\/docs\\/whatsapp\\/business-management-api\\/message-templates\\/utility-templates\"}]}]', 'APPROVED', 'NONE', NULL, NULL, '2026-12-12 16:15:01.033278', '2026-12-12 18:53:43.078398', '2026-12-12 19:15:01.033753'),
(5, 1, '1173456855010206', 'jaspers_market_plain_text_v1', 'en_US', 'MARKETING', '[{\"type\":\"BODY\",\"text\":\"Welcome to Jasper\\u2019s Market, your local grocery store providing farm-fresh produce and high-quality goods!\"}]', 'APPROVED', 'NONE', NULL, NULL, '2026-12-12 16:15:01.037320', '2026-12-12 18:53:43.082344', '2026-12-12 19:15:01.037683'),
(6, 1, '1137210529188743', 'order_confirmation', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been confirmed.\"}]', 'REJECTED', 'INVALID_FORMAT', '2026-12-12 15:58:48.135687', NULL, '2026-12-12 16:15:01.005743', '2026-12-12 18:58:48.136339', '2026-12-12 19:15:01.006347'),
(7, 1, '1177560631535877', 'order_confirmation_v2', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been confirmed.\"}]', 'REJECTED', 'INVALID_FORMAT', '2026-12-12 16:14:08.142978', NULL, '2026-12-18 04:28:08.085997', '2026-12-12 19:14:08.143573', '2026-12-18 07:28:08.086677'),
(17, 1, '1863249404889808', 'order_confirmation_v3', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been confirmed.\",\"example\":{\"body_text\":[[\"John\",\"ORD-10025\"]]}}]', 'REJECTED', 'INVALID_FORMAT', '2026-12-17 07:41:26.827514', NULL, '2026-12-18 04:28:08.074595', '2026-12-17 10:41:26.828750', '2026-12-18 07:28:08.074982'),
(20, 1, '4589953631148415', 'order_confirmation_v4', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, we have received your order and our team is preparing it for delivery. Thank you for shopping with us. We will notify you when your order is ready.\",\"example\":{\"body_text\":[[\"John\"]]}}]', 'PENDING', 'NONE', '2026-12-17 19:45:13.524157', NULL, '2026-12-18 04:28:08.070409', '2026-12-17 22:45:13.525347', '2026-12-18 07:28:08.070882'),
(60, 1, '2615885408890258', 'delivery_status_update_v1', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been dispatched and is on its way to you. Your expected delivery date is {{3}}. Thank you for shopping with us.\",\"example\":{\"body_text\":[[\"John\",\"ORD-10025\",\"20 December 2026\"]]}}]', 'PENDING', 'NONE', '2026-12-18 04:27:09.337116', NULL, '2026-12-18 04:28:08.065309', '2026-12-18 07:27:09.337902', '2026-12-18 07:28:08.066268');

--
-- Indexes for dumped tables
--

--
-- Indexes for table `incoming_messages`
--
ALTER TABLE `incoming_messages`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_incoming_provider_message_id` (`provider_message_id`),
  ADD KEY `idx_incoming_merchant` (`merchant_id`),
  ADD KEY `idx_incoming_account` (`whatsapp_account_id`),
  ADD KEY `idx_incoming_sender` (`sender_phone`),
  ADD KEY `idx_incoming_received` (`received_at`);

--
-- Indexes for table `merchants`
--
ALTER TABLE `merchants`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_merchants_email` (`email`),
  ADD UNIQUE KEY `uq_merchants_api_key_hash` (`api_key_hash`),
  ADD KEY `idx_merchants_status` (`status`);

--
-- Indexes for table `message_history`
--
ALTER TABLE `message_history`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `provider_message_id` (`provider_message_id`),
  ADD KEY `idx_recipient` (`recipient`),
  ADD KEY `idx_status` (`status`),
  ADD KEY `idx_created_at` (`created_at`),
  ADD KEY `idx_message_whatsapp_account` (`whatsapp_account_id`);

--
-- Indexes for table `scheduled_messages`
--
ALTER TABLE `scheduled_messages`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_scheduled_status_time` (`status`,`scheduled_at`),
  ADD KEY `idx_scheduled_whatsapp_account` (`whatsapp_account_id`);

--
-- Indexes for table `whatsapp_accounts`
--
ALTER TABLE `whatsapp_accounts`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_whatsapp_phone_number_id` (`phone_number_id`),
  ADD KEY `idx_whatsapp_merchant_id` (`merchant_id`),
  ADD KEY `idx_whatsapp_waba_id` (`waba_id`),
  ADD KEY `idx_whatsapp_connection_status` (`connection_status`);

--
-- Indexes for table `whatsapp_message_templates`
--
ALTER TABLE `whatsapp_message_templates`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_account_template_name_language` (`whatsapp_account_id`,`name`,`language`),
  ADD UNIQUE KEY `uq_account_meta_template` (`whatsapp_account_id`,`meta_template_id`),
  ADD KEY `idx_template_status` (`status`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `incoming_messages`
--
ALTER TABLE `incoming_messages`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=2;

--
-- AUTO_INCREMENT for table `merchants`
--
ALTER TABLE `merchants`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=7;

--
-- AUTO_INCREMENT for table `message_history`
--
ALTER TABLE `message_history`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=37;

--
-- AUTO_INCREMENT for table `scheduled_messages`
--
ALTER TABLE `scheduled_messages`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=7;

--
-- AUTO_INCREMENT for table `whatsapp_accounts`
--
ALTER TABLE `whatsapp_accounts`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=2;

--
-- AUTO_INCREMENT for table `whatsapp_message_templates`
--
ALTER TABLE `whatsapp_message_templates`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=65;

--
-- Constraints for dumped tables
--

--
-- Constraints for table `incoming_messages`
--
ALTER TABLE `incoming_messages`
  ADD CONSTRAINT `fk_incoming_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`) ON DELETE CASCADE;

--
-- Constraints for table `message_history`
--
ALTER TABLE `message_history`
  ADD CONSTRAINT `fk_message_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`) ON UPDATE CASCADE;

--
-- Constraints for table `scheduled_messages`
--
ALTER TABLE `scheduled_messages`
  ADD CONSTRAINT `fk_scheduled_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`) ON UPDATE CASCADE;

--
-- Constraints for table `whatsapp_accounts`
--
ALTER TABLE `whatsapp_accounts`
  ADD CONSTRAINT `fk_whatsapp_accounts_merchant` FOREIGN KEY (`merchant_id`) REFERENCES `merchants` (`id`) ON UPDATE CASCADE;

--
-- Constraints for table `whatsapp_message_templates`
--
ALTER TABLE `whatsapp_message_templates`
  ADD CONSTRAINT `fk_template_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
