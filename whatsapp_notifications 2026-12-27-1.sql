-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1:3307
-- Generation Time: Dec 27, 2026 at 06:55 AM
-- Server version: 10.4.32-MariaDB
-- PHP Version: 8.0.30

SET FOREIGN_KEY_CHECKS=0;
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
(6, 'ABC Company1', 'admin1@abc.co.ke', '988e832906b01b11338712a8f988f00c70235b557ff42aa9a708fb123490f7fd', 'active', '2026-12-03 12:09:02.332412', '2026-12-16 18:30:34.371533'),
(8, 'ABC Company2', 'admin@abcd.co.ke', 'de61dc3d23977e28bcdc901439f0f0c09b50aa26425a7c2c6088d1d2161ff789', 'active', '2026-12-20 11:35:50.402442', '2026-12-20 11:35:50.413504');

-- --------------------------------------------------------

--
-- Table structure for table `merchant_pricing`
--

CREATE TABLE `merchant_pricing` (
  `id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `currency` char(3) NOT NULL,
  `pricing_category` varchar(50) NOT NULL,
  `price_per_message` decimal(18,6) NOT NULL,
  `effective_from` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `effective_until` datetime(6) DEFAULT NULL,
  `status` enum('active','inactive') NOT NULL DEFAULT 'active',
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6)
) ;

-- --------------------------------------------------------

--
-- Table structure for table `merchant_wallets`
--

CREATE TABLE `merchant_wallets` (
  `id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `currency` char(3) NOT NULL DEFAULT 'KES',
  `available_balance` decimal(18,6) NOT NULL DEFAULT 0.000000,
  `reserved_balance` decimal(18,6) NOT NULL DEFAULT 0.000000,
  `status` enum('active','suspended') NOT NULL DEFAULT 'active',
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `merchant_wallets`
--

INSERT INTO `merchant_wallets` (`id`, `merchant_id`, `currency`, `available_balance`, `reserved_balance`, `status`, `created_at`, `updated_at`) VALUES
(1, 1, 'KES', 98900.000000, 200.000000, 'active', '2026-12-21 11:46:01.409364', '2026-12-26 23:58:31.889971'),
(2, 6, 'KES', 0.000000, 0.000000, 'active', '2026-12-21 11:46:01.409364', '2026-12-21 11:46:01.409364'),
(3, 8, 'KES', 0.000000, 0.000000, 'active', '2026-12-21 11:46:01.409364', '2026-12-21 11:46:01.409364');

-- --------------------------------------------------------

--
-- Table structure for table `merchant_wallet_transactions`
--

CREATE TABLE `merchant_wallet_transactions` (
  `id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `wallet_id` bigint(20) NOT NULL,
  `message_history_id` bigint(20) DEFAULT NULL,
  `transaction_type` enum('deposit','reservation','release','message_charge','refund','adjustment') NOT NULL,
  `amount` decimal(18,6) NOT NULL,
  `currency` char(3) NOT NULL DEFAULT 'KES',
  `reference` varchar(150) NOT NULL,
  `description` varchar(500) DEFAULT NULL,
  `status` enum('pending','completed','failed','reversed') NOT NULL DEFAULT 'completed',
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `merchant_wallet_transactions`
--

INSERT INTO `merchant_wallet_transactions` (`id`, `merchant_id`, `wallet_id`, `message_history_id`, `transaction_type`, `amount`, `currency`, `reference`, `description`, `status`, `created_at`) VALUES
(1, 1, 1, NULL, 'deposit', 100000.000000, 'KES', 'dev-wallet-credit-merchant-1-1797847404615498500', 'Development test wallet funding', 'completed', '2026-12-21 13:03:24.621416'),
(2, 1, 1, 41, 'reservation', 100.000000, 'KES', 'message-reservation-41', 'Reservation for WhatsApp message history 41', 'reversed', '2026-12-21 13:27:31.948916'),
(3, 1, 1, 41, 'message_charge', 100.000000, 'KES', 'message-charge-41', 'Billable WhatsApp message charge', 'completed', '2026-12-21 13:28:28.532365'),
(4, 1, 1, 42, 'reservation', 100.000000, 'KES', 'message-reservation-42', 'Reservation for WhatsApp message history 42', 'reversed', '2026-12-21 13:34:25.842811'),
(5, 1, 1, 42, 'message_charge', 100.000000, 'KES', 'message-charge-42', 'Billable WhatsApp message charge', 'completed', '2026-12-21 13:35:19.386441'),
(6, 1, 1, NULL, 'reservation', 100.000000, 'KES', 'wallet-refund-test-1797851375235828200-reservation', 'Local wallet refund test', 'reversed', '2026-12-21 14:09:35.239870'),
(7, 1, 1, NULL, 'release', 100.000000, 'KES', 'wallet-refund-test-1797851375235828200-release', 'Local wallet refund test', 'completed', '2026-12-21 14:09:35.254203'),
(8, 1, 1, 43, 'reservation', 100.000000, 'KES', 'webhook-failed-test-1797852087540448900-reservation', 'Failed webhook billing test', 'reversed', '2026-12-21 14:21:27.548004'),
(9, 1, 1, 43, 'release', 100.000000, 'KES', 'message-release-43', 'WhatsApp message failed; reserved funds released', 'completed', '2026-12-21 14:21:27.562049'),
(10, 1, 1, 44, 'reservation', 100.000000, 'KES', 'message-reservation-44', 'Reservation for WhatsApp message history 44', 'reversed', '2026-12-21 14:23:54.667169'),
(11, 1, 1, 44, 'message_charge', 100.000000, 'KES', 'message-charge-44', 'Billable WhatsApp message charge', 'completed', '2026-12-21 14:24:48.289822'),
(12, 1, 1, 45, 'reservation', 100.000000, 'KES', 'message-reservation-45', 'Reservation for WhatsApp message history 45', 'reversed', '2026-12-23 20:00:23.978087'),
(13, 1, 1, 46, 'reservation', 100.000000, 'KES', 'message-reservation-46', 'Reservation for WhatsApp message history 46', 'reversed', '2026-12-23 20:00:31.492627'),
(14, 1, 1, 45, 'message_charge', 100.000000, 'KES', 'message-charge-45', 'Billable WhatsApp message charge', 'completed', '2026-12-23 20:01:21.976466'),
(15, 1, 1, 46, 'message_charge', 100.000000, 'KES', 'message-charge-46', 'Billable WhatsApp message charge', 'completed', '2026-12-23 20:01:22.071205'),
(16, 1, 1, 47, 'reservation', 100.000000, 'KES', 'message-reservation-47', 'Bulk message reservation for history 47', 'reversed', '2026-12-23 20:26:27.268658'),
(17, 1, 1, 47, 'release', 100.000000, 'KES', 'message-release-47', 'Released after Meta rejected bulk message history 47', 'completed', '2026-12-23 20:26:28.268194'),
(18, 1, 1, 49, 'reservation', 100.000000, 'KES', 'message-reservation-49', 'Bulk message reservation for history 49', 'reversed', '2026-12-23 20:36:01.764418'),
(19, 1, 1, 49, 'release', 100.000000, 'KES', 'message-release-49', 'Released after Meta rejected bulk message history 49', 'completed', '2026-12-23 20:36:02.838604'),
(20, 1, 1, 50, 'reservation', 100.000000, 'KES', 'message-reservation-50', 'Bulk message reservation for history 50', 'reversed', '2026-12-23 20:50:00.187706'),
(21, 1, 1, 50, 'release', 100.000000, 'KES', 'message-release-50', 'Released after Meta rejected bulk message history 50', 'completed', '2026-12-23 20:50:01.278841'),
(22, 1, 1, 51, 'reservation', 100.000000, 'KES', 'message-reservation-51', 'Bulk message reservation for history 51', 'reversed', '2026-12-23 20:57:23.899274'),
(23, 1, 1, 51, 'message_charge', 100.000000, 'KES', 'message-charge-51', 'Billable WhatsApp message charge', 'completed', '2026-12-23 20:58:19.253791'),
(24, 1, 1, 52, 'reservation', 100.000000, 'KES', 'message-reservation-52', 'Bulk message reservation for history 52', 'reversed', '2026-12-23 21:03:40.933053'),
(25, 1, 1, 52, 'release', 100.000000, 'KES', 'message-release-52', 'Released after Meta rejected bulk message history 52', 'completed', '2026-12-23 21:03:42.176022'),
(26, 1, 1, 54, 'reservation', 100.000000, 'KES', 'message-reservation-54', 'Bulk message reservation for history 54', 'reversed', '2026-12-23 21:21:20.709764'),
(27, 1, 1, 54, 'message_charge', 100.000000, 'KES', 'message-charge-54', 'Billable WhatsApp message charge', 'completed', '2026-12-23 21:22:15.006373'),
(28, 1, 1, 55, 'reservation', 100.000000, 'KES', 'message-reservation-55', 'Bulk message reservation for history 55', 'reversed', '2026-12-25 12:31:50.457608'),
(29, 1, 1, 55, 'message_charge', 100.000000, 'KES', 'message-charge-55', 'Billable WhatsApp message charge', 'completed', '2026-12-25 12:32:54.713883'),
(30, 1, 1, 56, 'reservation', 100.000000, 'KES', 'message-reservation-56', 'Bulk message reservation for history 56', 'reversed', '2026-12-25 20:22:05.588896'),
(31, 1, 1, 56, 'release', 100.000000, 'KES', 'message-release-56', 'Released after Meta rejected bulk message history 56', 'completed', '2026-12-25 20:22:17.661650'),
(32, 1, 1, 57, 'reservation', 100.000000, 'KES', 'message-reservation-57', 'Bulk message reservation for history 57', 'reversed', '2026-12-25 20:22:23.632570'),
(33, 1, 1, 57, 'release', 100.000000, 'KES', 'message-release-57', 'Released after Meta rejected bulk message history 57', 'completed', '2026-12-25 20:22:23.679524'),
(34, 1, 1, 58, 'reservation', 100.000000, 'KES', 'message-reservation-58', 'Bulk message reservation for history 58', 'reversed', '2026-12-25 21:00:58.463304'),
(35, 1, 1, 58, 'release', 100.000000, 'KES', 'message-release-58', 'Released after Meta rejected bulk message history 58', 'completed', '2026-12-25 21:00:58.486189'),
(36, 1, 1, 59, 'reservation', 100.000000, 'KES', 'message-reservation-59', 'Bulk message reservation for history 59', 'reversed', '2026-12-25 21:57:38.928312'),
(37, 1, 1, 60, 'reservation', 100.000000, 'KES', 'message-reservation-60', 'Bulk message reservation for history 60', 'completed', '2026-12-25 21:58:15.826856'),
(38, 1, 1, 61, 'reservation', 100.000000, 'KES', 'message-reservation-61', 'Bulk message reservation for history 61', 'completed', '2026-12-25 21:58:34.609121'),
(39, 1, 1, 59, 'message_charge', 100.000000, 'KES', 'message-charge-59', 'Billable WhatsApp message charge', 'completed', '2026-12-25 21:58:40.411027'),
(40, 1, 1, 62, 'reservation', 100.000000, 'KES', 'message-reservation-62', 'Scheduled WhatsApp message reservation #62', 'reversed', '2026-12-26 23:48:06.300736'),
(41, 1, 1, 62, 'release', 100.000000, 'KES', 'message-release-62', 'Scheduled WhatsApp message #8 failed', 'completed', '2026-12-26 23:48:54.831610'),
(42, 1, 1, 63, 'reservation', 100.000000, 'KES', 'message-reservation-63', 'Scheduled WhatsApp message reservation #63', 'reversed', '2026-12-26 23:51:08.230271'),
(43, 1, 1, 63, 'release', 100.000000, 'KES', 'message-release-63', 'Scheduled WhatsApp message #9 failed', 'completed', '2026-12-26 23:52:54.161416'),
(44, 1, 1, 64, 'reservation', 100.000000, 'KES', 'message-reservation-64', 'Scheduled WhatsApp message reservation #64', 'reversed', '2026-12-26 23:58:14.105223'),
(45, 1, 1, 64, 'release', 100.000000, 'KES', 'message-release-64', 'Scheduled WhatsApp message #10 cancelled', 'completed', '2026-12-26 23:58:31.890581');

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
(36, '', '', '', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"\",\"to\":\"\",\"type\":\"\",\"template\":{\"name\":\"\",\"language\":{\"code\":\"\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'invalid phone number: use international format without +, e.g. 254712345678', '2026-12-18 07:20:52.970547', '2026-12-18 07:20:52.975067', 1),
(37, '254719178125', 'jaspers_market_order_confirmation_v1', 'en_US', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"jaspers_market_order_confirmation_v1\",\"language\":{\"code\":\"en_US\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Rogers\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"15 December 2026\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (jaspers_market_order_confirmation_v1) does not exist in en_US\"},\"fbtrace_id\":\"A9pNw3aaw1MOe7FqL1VB-nv\"}}', '2026-12-20 11:20:38.293254', '2026-12-20 11:20:39.836475', 1),
(38, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-20 08:24:56.991577', NULL, NULL, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNzlBNjQ1NDRFQjg1NDFCNzdGAA==', 'accepted', NULL, '2026-12-20 11:24:54.811321', '2026-12-20 11:24:56.991577', 1),
(39, '25419494950', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"25419494950\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#131030) Recipient phone number not in allowed list\",\"code\":131030,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"Recipient phone number not in allowed list: Add recipient phone number to recipient list and try again.\"},\"fbtrace_id\":\"Az6gb5EHvfPo2U0Ase1PWaf\"}}', '2026-12-20 11:50:07.079991', '2026-12-20 11:50:08.021262', 1),
(40, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-20 12:37:53.993943', '2026-12-20 12:38:46.000000', '2026-12-20 12:38:46.000000', '2026-12-20 12:38:56.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQzVGMENFQzY3QUE3MEJFMDYwAA==', 'delivered', NULL, '2026-12-20 15:37:52.569842', '2026-12-20 15:38:56.274237', 1),
(41, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-21 10:27:33.583284', '2026-12-21 10:28:28.000000', '2026-12-21 10:28:28.000000', '2026-12-21 10:37:04.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSODc5QzFFRDY3NUQ5QzZDNjg3AA==', 'read', NULL, '2026-12-21 13:27:31.941087', '2026-12-21 13:37:03.904132', 1),
(42, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-21 10:34:26.997775', '2026-12-21 10:35:19.000000', '2026-12-21 10:35:19.000000', '2026-12-21 10:37:04.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNjZDMkM0MEZCREUyQUMxQUMyAA==', 'read', NULL, '2026-12-21 13:34:25.834009', '2026-12-21 13:37:04.025982', 1),
(43, '254700000001', NULL, NULL, 'template', 'immediate', NULL, NULL, NULL, '2026-12-21 14:21:27.542348', '2026-12-21 14:21:27.542348', NULL, NULL, 'webhook-failed-test-1797852087540448900', 'failed', 'Simulated duplicate failure event', '2026-12-21 14:21:27.542348', '2026-12-21 14:21:27.567072', 1),
(44, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-21 11:23:56.040481', '2026-12-21 11:24:48.000000', '2026-12-21 11:24:48.000000', '2026-12-21 11:26:50.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSMTZGQzk0NjlGMEI2RERFODlGAA==', 'read', NULL, '2026-12-21 14:23:54.655582', '2026-12-21 14:26:50.198155', 1),
(45, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-23 17:00:26.201296', '2026-12-23 17:01:21.000000', '2026-12-23 17:01:22.000000', NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQUQwRTVBOEEwQjNDMEMwRkJCAA==', 'delivered', NULL, '2026-12-23 20:00:23.954140', '2026-12-23 20:01:21.965320', 1),
(46, '254712622099', 'delivery_status_update_v1', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"delivery_status_update_v1\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"},{\"type\":\"text\",\"text\":\"ORD-10025\"},{\"type\":\"text\",\"text\":\"20 December 2026\"}]}]}}', NULL, NULL, '2026-12-23 17:00:32.016244', '2026-12-23 17:01:21.000000', '2026-12-23 17:01:22.000000', '2026-12-23 17:44:29.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSMkI4MjQzNEY3QTczQThGNTZCAA==', 'read', NULL, '2026-12-23 20:00:31.309617', '2026-12-23 20:50:01.876210', 1),
(47, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#132000) Number of parameters does not match the expected number of params\",\"code\":132000,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"body: number of localizable_params (0) does not match the expected number of params (1)\"},\"fbtrace_id\":\"AfktI0EceSW5KARNueRunIw\"}}', '2026-12-23 20:26:27.248342', '2026-12-23 20:26:28.287433', 1),
(48, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 7, '2026-12-24 07:00:00.000000', NULL, NULL, NULL, NULL, NULL, 'cancelled', NULL, '2026-12-23 20:28:42.936327', '2026-12-23 20:32:48.493565', 1),
(49, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#132000) Number of parameters does not match the expected number of params\",\"code\":132000,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"body: number of localizable_params (0) does not match the expected number of params (1)\"},\"fbtrace_id\":\"AH0rY6hzU_urH6i4p7yGTCW\"}}', '2026-12-23 20:36:01.757154', '2026-12-23 20:36:02.853001', 1),
(50, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#132000) Number of parameters does not match the expected number of params\",\"code\":132000,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"body: number of localizable_params (0) does not match the expected number of params (1)\"},\"fbtrace_id\":\"Ab78pCnEm1mUrpzWeqJ_mpf\"}}', '2026-12-23 20:50:00.181391', '2026-12-23 20:50:01.283948', 1),
(51, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, '2026-12-23 17:57:25.197966', '2026-12-23 17:58:16.000000', '2026-12-23 17:58:17.000000', '2026-12-23 17:59:28.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSMEJBNzVDRDQzNDY0NTNDMjdGAA==', 'read', NULL, '2026-12-23 20:57:23.893627', '2026-12-23 20:59:30.348620', 1),
(52, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"}}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 400: {\"error\":{\"message\":\"(#132000) Number of parameters does not match the expected number of params\",\"code\":132000,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"body: number of localizable_params (0) does not match the expected number of params (1)\"},\"fbtrace_id\":\"Alwfb43yQZ-bBbDodR3_5P4\"}}', '2026-12-23 21:03:40.920292', '2026-12-23 21:03:42.190199', 1),
(53, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'Wallet reservation failed: insufficient wallet balance: available 50.000000 KES, required 100.000000 KES', '2026-12-23 21:19:18.689083', '2026-12-23 21:19:18.694163', 1),
(54, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, '2026-12-23 18:21:21.767511', '2026-12-23 18:22:13.000000', '2026-12-23 18:22:13.000000', NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRjgzRkNFNDY1MjEyNjBERkJCAA==', 'delivered', NULL, '2026-12-23 21:21:20.703300', '2026-12-23 21:22:14.996678', 1),
(55, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, '2026-12-25 09:31:59.363989', '2026-12-25 09:32:52.000000', '2026-12-25 09:32:53.000000', NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRDU1MUNFQjMwRDE4OUNDOEY5AA==', 'delivered', NULL, '2026-12-25 12:31:50.446802', '2026-12-25 12:32:54.705529', 1),
(56, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'failed to connect to WhatsApp API: Post \"https://graph.facebook.com/v25.0/1478742568651190/messages\": dial tcp: lookup graph.facebook.com: no such host', '2026-12-25 20:22:05.574465', '2026-12-25 20:22:17.670610', 1),
(57, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'failed to connect to WhatsApp API: Post \"https://graph.facebook.com/v25.0/1478742568651190/messages\": dial tcp: lookup graph.facebook.com: no such host', '2026-12-25 20:22:23.600661', '2026-12-25 20:22:23.685601', 1),
(58, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'failed', 'failed to connect to WhatsApp API: Post \"https://graph.facebook.com/v25.0/1478742568651190/messages\": dial tcp: lookup graph.facebook.com: no such host', '2026-12-25 21:00:58.454434', '2026-12-25 21:00:58.492203', 1),
(59, '254712622099', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"John\"}]}]}}', NULL, NULL, '2026-12-25 18:57:44.553204', '2026-12-25 18:58:37.000000', '2026-12-25 18:58:38.000000', '2026-12-25 18:58:52.000000', 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRUI3NjVEOEQwQzY1NTQyRjQ2AA==', 'read', NULL, '2026-12-25 21:57:38.920919', '2026-12-25 21:58:54.788031', 1),
(60, '254719178125', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Edith\"}]}]}}', NULL, NULL, '2026-12-25 18:58:16.909639', '2026-12-25 18:59:08.000000', NULL, NULL, 'wamid.HBgMMjU0NzE5MTc4MTI1FQIAERgSNzk4NEIzMEExQzUxNDgwMDQzAA==', 'sent', NULL, '2026-12-25 21:58:15.818045', '2026-12-25 21:59:10.538991', 1),
(61, '254719178125', 'order_confirmation_v4', 'en', 'template', 'immediate', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254719178125\",\"type\":\"template\",\"template\":{\"name\":\"order_confirmation_v4\",\"language\":{\"code\":\"en\"},\"components\":[{\"type\":\"body\",\"parameters\":[{\"type\":\"text\",\"text\":\"Edithnkiro\"}]}]}}', NULL, NULL, '2026-12-25 18:58:35.153355', '2026-12-25 18:59:09.000000', NULL, NULL, 'wamid.HBgMMjU0NzE5MTc4MTI1FQIAERgSNEVENUE3RTM0NjlCQzJGMEQ2AA==', 'sent', NULL, '2026-12-25 21:58:34.591850', '2026-12-25 21:59:10.615755', 1),
(62, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 8, '2026-12-26 20:48:52.000000', NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (hello_world) does not exist in en_US\"},\"fbtrace_id\":\"AurnjQgGlh8uiFnn2QVLGKd\"}}', '2026-12-26 23:48:06.296492', '2026-12-26 23:48:54.814715', 1),
(63, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 9, '2026-12-26 20:52:52.000000', NULL, NULL, NULL, NULL, NULL, 'failed', 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (hello_world) does not exist in en_US\"},\"fbtrace_id\":\"A-MBi-Gx5DSmB64hBCvDg_2\"}}', '2026-12-26 23:51:08.226795', '2026-12-26 23:52:54.154307', 1),
(64, '254712622099', 'hello_world', 'en_US', 'template', 'scheduled', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', 10, '2026-12-26 21:02:52.000000', NULL, NULL, NULL, NULL, NULL, 'cancelled', NULL, '2026-12-26 23:58:14.102705', '2026-12-26 23:58:31.886923', 1);

-- --------------------------------------------------------

--
-- Table structure for table `message_usage_records`
--

CREATE TABLE `message_usage_records` (
  `id` bigint(20) NOT NULL,
  `message_history_id` bigint(20) NOT NULL,
  `merchant_id` bigint(20) NOT NULL,
  `whatsapp_account_id` bigint(20) NOT NULL,
  `provider_message_id` varchar(255) NOT NULL,
  `recipient_id` varchar(20) DEFAULT NULL,
  `meta_billable` tinyint(1) NOT NULL,
  `meta_cost` decimal(18,6) DEFAULT NULL,
  `meta_cost_currency` char(3) DEFAULT NULL,
  `meta_cost_source` varchar(100) DEFAULT NULL,
  `meta_cost_recorded_at` datetime(6) DEFAULT NULL,
  `pricing_model` varchar(50) DEFAULT NULL,
  `pricing_category` varchar(50) DEFAULT NULL,
  `pricing_type` varchar(50) DEFAULT NULL,
  `pricing_subtype` varchar(50) DEFAULT NULL,
  `pricing_details` longtext DEFAULT NULL,
  `delivered_at` datetime(6) NOT NULL,
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Dumping data for table `message_usage_records`
--

INSERT INTO `message_usage_records` (`id`, `message_history_id`, `merchant_id`, `whatsapp_account_id`, `provider_message_id`, `recipient_id`, `meta_billable`, `meta_cost`, `meta_cost_currency`, `meta_cost_source`, `meta_cost_recorded_at`, `pricing_model`, `pricing_category`, `pricing_type`, `pricing_subtype`, `pricing_details`, `delivered_at`, `created_at`) VALUES
(1, 40, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQzVGMENFQzY3QUE3MEJFMDYwAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-20 12:38:46.000000', '2026-12-20 15:38:46.820833'),
(3, 41, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSODc5QzFFRDY3NUQ5QzZDNjg3AA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-21 10:28:28.000000', '2026-12-21 13:28:28.535340'),
(4, 42, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSNjZDMkM0MEZCREUyQUMxQUMyAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-21 10:35:19.000000', '2026-12-21 13:35:19.388195'),
(7, 44, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSMTZGQzk0NjlGMEI2RERFODlGAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-21 11:24:48.000000', '2026-12-21 14:24:48.293005'),
(11, 45, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSQUQwRTVBOEEwQjNDMEMwRkJCAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-23 17:01:22.000000', '2026-12-23 20:01:22.046654'),
(12, 46, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSMkI4MjQzNEY3QTczQThGNTZCAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-23 17:01:22.000000', '2026-12-23 20:01:22.082892'),
(14, 51, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSMEJBNzVDRDQzNDY0NTNDMjdGAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-23 17:58:17.000000', '2026-12-23 20:58:19.255348'),
(16, 54, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRjgzRkNFNDY1MjEyNjBERkJCAA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-23 18:22:13.000000', '2026-12-23 21:22:15.007436'),
(17, 55, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRDU1MUNFQjMwRDE4OUNDOEY5AA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-25 09:32:53.000000', '2026-12-25 12:32:54.719160'),
(18, 59, 1, 1, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRUI3NjVEOEQwQzY1NTQyRjQ2AA==', '254712622099', 1, NULL, NULL, NULL, NULL, 'PMP', 'utility', 'regular', NULL, '{\"billable\":true,\"pricing_model\":\"PMP\",\"category\":\"utility\",\"type\":\"regular\"}', '2026-12-25 18:58:38.000000', '2026-12-25 21:58:40.414896');

-- --------------------------------------------------------

--
-- Table structure for table `platform_pricing`
--

CREATE TABLE `platform_pricing` (
  `id` bigint(20) NOT NULL,
  `currency` char(3) NOT NULL,
  `pricing_category` varchar(50) NOT NULL,
  `price_per_message` decimal(18,6) NOT NULL,
  `effective_from` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `effective_until` datetime(6) DEFAULT NULL,
  `status` enum('active','inactive') NOT NULL DEFAULT 'active',
  `created_at` datetime(6) NOT NULL DEFAULT current_timestamp(6),
  `updated_at` datetime(6) NOT NULL DEFAULT current_timestamp(6) ON UPDATE current_timestamp(6)
) ;

--
-- Dumping data for table `platform_pricing`
--

INSERT INTO `platform_pricing` (`id`, `currency`, `pricing_category`, `price_per_message`, `effective_from`, `effective_until`, `status`, `created_at`, `updated_at`) VALUES
(1, 'KES', 'MARKETING', 1050.000000, '2026-12-21 12:57:34.000000', NULL, 'active', '2026-12-21 12:57:34.792610', '2026-12-21 12:57:34.792610'),
(2, 'KES', 'UTILITY', 100.000000, '2026-12-21 12:57:34.000000', NULL, 'active', '2026-12-21 12:57:34.792610', '2026-12-21 12:57:34.792610');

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
(6, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-12 09:48:00.000000', 'sent', 1, NULL, 'wamid.HBgMMjU0NzEyNjIyMDk5FQIAERgSRDQ2RjREOERCMTAwRENBQzY5AA==', '2026-12-12 12:46:16.073809', '2026-12-12 12:48:03.753479', 1),
(7, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-24 07:00:00.000000', 'cancelled', 0, NULL, NULL, '2026-12-23 20:28:42.934435', '2026-12-23 20:32:48.492750', 1),
(8, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-26 20:48:52.000000', 'failed', 1, 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (hello_world) does not exist in en_US\"},\"fbtrace_id\":\"AurnjQgGlh8uiFnn2QVLGKd\"}}', NULL, '2026-12-26 23:48:06.293503', '2026-12-26 23:48:54.812058', 1),
(9, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-26 20:52:52.000000', 'failed', 1, 'WhatsApp API returned HTTP 404: {\"error\":{\"message\":\"(#132001) Template name does not exist in the translation\",\"code\":132001,\"type\":\"OAuthException\",\"error_data\":{\"messaging_product\":\"whatsapp\",\"details\":\"template name (hello_world) does not exist in en_US\"},\"fbtrace_id\":\"A-MBi-Gx5DSmB64hBCvDg_2\"}}', NULL, '2026-12-26 23:51:08.211762', '2026-12-26 23:52:54.140262', 1),
(10, '254712622099', 'hello_world', 'en_US', '{\"whatsapp_account_id\":1,\"messaging_product\":\"whatsapp\",\"to\":\"254712622099\",\"type\":\"template\",\"template\":{\"name\":\"hello_world\",\"language\":{\"code\":\"en_US\"}}}', '2026-12-26 21:02:52.000000', 'cancelled', 0, NULL, NULL, '2026-12-26 23:58:14.101891', '2026-12-26 23:58:31.886055', 1);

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
(1, 1, '1037884682660700', '2800175117110004', '1478742568651190', '+1 555-137-3695', 'Test Number', 'wnSiFkNDbLK/22w7yyIHa0F0Gb15BZrEEC1l3aH2gfddbASmDGauT8xdq3bfy0ZSQ1LNHpFVe5xIa5Jj0fOQrUYyvE65C6a4g716KlT/mDh4Mbq1OAeDiSfItF9zCpmaPwWlC/iJfVwNvHoF6B6qNKgQ4EHwgqyP0yzYNsvqgIQqu03C6K9einb52FukRsK92i3wko6QV0rXFQUlBYdHNuJGrIDmTkLTM8R4cbg7lWkUPak6zkPmE91Q1Y1+RfO0hXVpgKCA10B3+Xy0Aof5HEDKW+3+/RskcwFKU8E+usC0gPTIvLCcYVu9CpHoCNywsoQvYK6nDlNG24NTFLLaMpV9OMdoyTvYlT8LNQqeOC4uxM5Klpk1Bqd4fS6kCI3qFddAaGXjKFvMit41fW4nJqf48v0g0zFPM4taNed5W+uPHnvco4e6ItWDDp1WpHztmFedT4/FiEh1N8CUBTC8l3XMcA/yaEUC89i37o3WtWB+tfXBk50G09E+vYkjIIOWA0wCTK/U1B7v2qctGIxTarYbhoz2cONzZO+w', '2027-02-19 07:59:25.311812', 'connected', '2026-12-21 07:59:26.311812', NULL, '2026-12-11 12:16:01.365979', '2026-12-21 10:59:26.317160');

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
(7, 1, '1177560631535877', 'order_confirmation_v2', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been confirmed.\"}]', 'REJECTED', 'INVALID_FORMAT', '2026-12-12 16:14:08.142978', NULL, '2026-12-21 07:55:44.757043', '2026-12-12 19:14:08.143573', '2026-12-21 10:55:44.757429'),
(17, 1, '1863249404889808', 'order_confirmation_v3', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been confirmed.\",\"example\":{\"body_text\":[[\"John\",\"ORD-10025\"]]}}]', 'REJECTED', 'INVALID_FORMAT', '2026-12-17 07:41:26.827514', NULL, '2026-12-21 07:55:44.746411', '2026-12-17 10:41:26.828750', '2026-12-21 10:55:44.746704'),
(20, 1, '4589953631148415', 'order_confirmation_v4', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, we have received your order and our team is preparing it for delivery. Thank you for shopping with us. We will notify you when your order is ready.\",\"example\":{\"body_text\":[[\"John\"]]}}]', 'APPROVED', 'NONE', '2026-12-17 19:45:13.524157', NULL, '2026-12-21 07:55:44.742092', '2026-12-17 22:45:13.525347', '2026-12-21 10:55:44.742379'),
(60, 1, '2615885408890258', 'delivery_status_update_v1', 'en', 'UTILITY', '[{\"type\":\"BODY\",\"text\":\"Hello {{1}}, your order {{2}} has been dispatched and is on its way to you. Your expected delivery date is {{3}}. Thank you for shopping with us.\",\"example\":{\"body_text\":[[\"John\",\"ORD-10025\",\"20 December 2026\"]]}}]', 'APPROVED', 'NONE', '2026-12-18 04:27:09.337116', NULL, '2026-12-21 07:55:44.735722', '2026-12-18 07:27:09.337902', '2026-12-21 10:55:44.736335');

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
-- Indexes for table `merchant_pricing`
--
ALTER TABLE `merchant_pricing`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_merchant_pricing_lookup` (`merchant_id`,`currency`,`pricing_category`,`status`,`effective_from`);

--
-- Indexes for table `merchant_wallets`
--
ALTER TABLE `merchant_wallets`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_wallet_merchant` (`merchant_id`);

--
-- Indexes for table `merchant_wallet_transactions`
--
ALTER TABLE `merchant_wallet_transactions`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_wallet_transaction_reference` (`reference`),
  ADD KEY `idx_wallet_transactions_merchant_date` (`merchant_id`,`created_at`),
  ADD KEY `idx_wallet_transactions_wallet_date` (`wallet_id`,`created_at`),
  ADD KEY `idx_wallet_transactions_message` (`message_history_id`);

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
-- Indexes for table `message_usage_records`
--
ALTER TABLE `message_usage_records`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_usage_message_history` (`message_history_id`),
  ADD UNIQUE KEY `uq_usage_provider_message` (`provider_message_id`),
  ADD KEY `idx_usage_merchant_date` (`merchant_id`,`delivered_at`),
  ADD KEY `idx_usage_account_date` (`whatsapp_account_id`,`delivered_at`),
  ADD KEY `idx_usage_billable_date` (`meta_billable`,`delivered_at`);

--
-- Indexes for table `platform_pricing`
--
ALTER TABLE `platform_pricing`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_platform_pricing_lookup` (`currency`,`pricing_category`,`status`,`effective_from`);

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
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=9;

--
-- AUTO_INCREMENT for table `merchant_pricing`
--
ALTER TABLE `merchant_pricing`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `merchant_wallets`
--
ALTER TABLE `merchant_wallets`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=4;

--
-- AUTO_INCREMENT for table `merchant_wallet_transactions`
--
ALTER TABLE `merchant_wallet_transactions`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=46;

--
-- AUTO_INCREMENT for table `message_history`
--
ALTER TABLE `message_history`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=65;

--
-- AUTO_INCREMENT for table `message_usage_records`
--
ALTER TABLE `message_usage_records`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=20;

--
-- AUTO_INCREMENT for table `platform_pricing`
--
ALTER TABLE `platform_pricing`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `scheduled_messages`
--
ALTER TABLE `scheduled_messages`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=11;

--
-- AUTO_INCREMENT for table `whatsapp_accounts`
--
ALTER TABLE `whatsapp_accounts`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=2;

--
-- AUTO_INCREMENT for table `whatsapp_message_templates`
--
ALTER TABLE `whatsapp_message_templates`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=77;

--
-- Constraints for dumped tables
--

--
-- Constraints for table `incoming_messages`
--
ALTER TABLE `incoming_messages`
  ADD CONSTRAINT `fk_incoming_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`) ON DELETE CASCADE;

--
-- Constraints for table `merchant_pricing`
--
ALTER TABLE `merchant_pricing`
  ADD CONSTRAINT `fk_merchant_pricing_merchant` FOREIGN KEY (`merchant_id`) REFERENCES `merchants` (`id`);

--
-- Constraints for table `merchant_wallets`
--
ALTER TABLE `merchant_wallets`
  ADD CONSTRAINT `fk_wallet_merchant` FOREIGN KEY (`merchant_id`) REFERENCES `merchants` (`id`);

--
-- Constraints for table `merchant_wallet_transactions`
--
ALTER TABLE `merchant_wallet_transactions`
  ADD CONSTRAINT `fk_wallet_transaction_merchant` FOREIGN KEY (`merchant_id`) REFERENCES `merchants` (`id`),
  ADD CONSTRAINT `fk_wallet_transaction_message` FOREIGN KEY (`message_history_id`) REFERENCES `message_history` (`id`),
  ADD CONSTRAINT `fk_wallet_transaction_wallet` FOREIGN KEY (`wallet_id`) REFERENCES `merchant_wallets` (`id`);

--
-- Constraints for table `message_history`
--
ALTER TABLE `message_history`
  ADD CONSTRAINT `fk_message_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`) ON UPDATE CASCADE;

--
-- Constraints for table `message_usage_records`
--
ALTER TABLE `message_usage_records`
  ADD CONSTRAINT `fk_usage_merchant` FOREIGN KEY (`merchant_id`) REFERENCES `merchants` (`id`),
  ADD CONSTRAINT `fk_usage_message_history` FOREIGN KEY (`message_history_id`) REFERENCES `message_history` (`id`),
  ADD CONSTRAINT `fk_usage_whatsapp_account` FOREIGN KEY (`whatsapp_account_id`) REFERENCES `whatsapp_accounts` (`id`);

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
SET FOREIGN_KEY_CHECKS=1;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
