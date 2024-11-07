-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Servidor: localhost
-- Tiempo de generación: 31-10-2024 a las 04:17:10
-- Versión del servidor: 10.4.28-MariaDB
-- Versión de PHP: 8.2.4

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Base de datos: `vet`
--

-- --------------------------------------------------------

--
-- Estructura de tabla para la tabla `mascotas`
--

CREATE TABLE `mascotas` (
  `UID` varchar(8) NOT NULL,
  `NombreM` varchar(16) NOT NULL,
  `Nombre` varchar(64) NOT NULL,
  `Email` varchar(255) NOT NULL,
  `Especie` varchar(32) DEFAULT NULL,
  `Raza` varchar(32) DEFAULT NULL,
  `Sexo` varchar(16) DEFAULT NULL,
  `Talla` varchar(32) DEFAULT NULL,
  `RasgosEspecificos` varchar(128) DEFAULT NULL,
  `FechaNacimiento` date DEFAULT NULL,
  `Vacunacion` year(4) DEFAULT NULL,
  `UltimaVezVisto` date DEFAULT NULL,
  `Ubicacion` varchar(128) DEFAULT NULL,
  `Latitud` float DEFAULT NULL,
  `Longitud` float DEFAULT NULL,
  `Caracteristicas` varchar(1024) DEFAULT NULL,
  `Recomendaciones` varchar(1024) DEFAULT NULL,
  `CondicionMedica` varchar(256) DEFAULT NULL,
  `Extraviado` tinyint(1) NOT NULL DEFAULT 0,
  `RutaImagen` varchar(256) NOT NULL,
  `CreatedAt` datetime DEFAULT current_timestamp(),
  `UpdatedAt` datetime DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `DeletedAt` datetime DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Estructura de tabla para la tabla `tags`
--

CREATE TABLE `tags` (
  `UID` varchar(8) NOT NULL,
  `URL` varchar(256) NOT NULL,
  `Asignado` tinyint(1) NOT NULL DEFAULT 0,
  `FechaAsignacion` date DEFAULT NULL,
  `FechaCreacion` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Volcado de datos para la tabla `tags`
--

INSERT INTO `tags` (`UID`, `URL`, `Asignado`, `FechaAsignacion`, `FechaCreacion`) VALUES
('0i3bNC', 'http://example.com/api/v1/resource?uid=0i3bNC&timestamp=1729627913&token=DA0Krf7kZhCo2we', 0, NULL, '2024-10-22 14:16:00'),
('1Yp9Vx', 'http://example.com/api/v1/resource?uid=1Yp9Vx&timestamp=1729106414&token=TW0GGnT7DeIIK6Y', 1, NULL, '2024-10-22 14:16:00'),
('2D0jSf', 'http://example.com/api/v1/resource?uid=2D0jSf&timestamp=1729630393&token=lvmVGP9rk7zk7lL', 0, NULL, '2024-10-22 14:53:13'),
('6hNNLz', 'http://example.com/api/v1/resource?uid=6hNNLz&timestamp=1729629999&token=inhCsDBY3qExIQY', 0, NULL, '2024-10-22 14:46:39'),
('6huxsG', 'http://example.com/api/v1/resource?uid=6huxsG&timestamp=1729628622&token=s4nMKCA2fIcAKE1', 0, NULL, '2024-10-22 14:23:42'),
('a61fC4', 'http://example.com/api/v1/resource?uid=a61fC4&timestamp=1729721496&token=S3eMupzI4bzGQ4u', 1, '2024-10-28', '2024-10-23 16:11:36'),
('bO5iwL', 'http://example.com/api/v1/resource?uid=bO5iwL&timestamp=1729274219&token=5k5UE4656zAL8dZ', 1, '2024-10-18', '2024-10-22 14:16:00'),
('c8oCvS', 'http://example.com/api/v1/resource?uid=c8oCvS&timestamp=1729630282&token=dBi7whKCaDEjeTq', 0, NULL, '2024-10-22 14:51:22'),
('elokr8', 'http://example.com/api/v1/resource?uid=elokr8&timestamp=1729628481&token=KusgHeERQ1yzLj8', 0, NULL, '2024-10-22 14:21:21'),
('FtZDNs', 'http://example.com/api/v1/resource?uid=FtZDNs&timestamp=1729272737&token=dELsWpsFPM4Nz0J', 1, '2024-10-18', '2024-10-22 14:16:00'),
('hFZElV', 'http://example.com/api/v1/resource?uid=hFZElV&timestamp=1728936911&token=8hwGHAndLFoFcmc', 1, '2024-10-18', '2024-10-22 14:16:00'),
('huq8mh', 'http://example.com/api/v1/resource?uid=huq8mh&timestamp=1729274363&token=zd2vA2snm2assaA', 0, NULL, '2024-10-22 14:16:00'),
('HuRPYc', 'http://example.com/api/v1/resource?uid=HuRPYc&timestamp=1729630617&token=Tkf5QURCA6OEEYI', 0, NULL, '2024-10-22 14:56:57'),
('it4LDk', 'http://example.com/api/v1/resource?uid=it4LDk&timestamp=1729272776&token=l0XnXChOmjfNV1I', 0, NULL, '2024-10-22 14:16:00'),
('iwCJlK', 'http://example.com/api/v1/resource?uid=iwCJlK&timestamp=1729628200&token=xzp7uvIZ6hzSehD', 0, NULL, '2024-10-22 14:16:40'),
('jR01Wv', 'http://example.com/api/v1/resource?uid=jR01Wv&timestamp=1729629611&token=2pjmlYZ5pxfnzqz', 0, NULL, '2024-10-22 14:40:11'),
('KBXH44', 'http://example.com/api/v1/resource?uid=KBXH44&timestamp=1729710534&token=94pezRZbLeF3SE3', 1, '2024-10-28', '2024-10-23 13:08:54'),
('LMignm', 'http://example.com/api/v1/resource?uid=LMignm&timestamp=1729020393&token=ZRxDrpjQXB8ImlG', 0, NULL, '2024-10-22 14:16:00'),
('m2ku8Z', 'http://example.com/api/v1/resource?uid=m2ku8Z&timestamp=1729899668&token=96CWWq6IscXklZl', 1, '2024-10-28', '2024-10-25 17:41:08'),
('mAyPvH', 'http://example.com/api/v1/resource?uid=mAyPvH&timestamp=1729630159&token=rD6BmNrzoInJFcx', 0, NULL, '2024-10-22 14:49:19'),
('QffWCf', 'http://example.com/api/v1/resource?uid=QffWCf&timestamp=1729628234&token=NUCUVKyyMifv9dK', 0, NULL, '2024-10-22 14:17:14'),
('qZgxMk', 'http://example.com/api/v1/resource?uid=qZgxMk&timestamp=1729627679&token=d7V7lRvF1mWGYlL', 0, NULL, '2024-10-22 14:16:00'),
('rabOBz', 'http://example.com/api/v1/resource?uid=rabOBz&timestamp=1729627701&token=KoD20EDh4zkEO6Y', 0, NULL, '2024-10-22 14:16:00'),
('rijvXZ', 'http://example.com/api/v1/resource?uid=rijvXZ&timestamp=1729627660&token=Ef6509GVBAJ8xMK', 0, NULL, '2024-10-22 14:16:00'),
('T3vvlt', 'http://example.com/api/v1/resource?uid=T3vvlt&timestamp=1729294264&token=AifTXjTgNYJU1rt', 0, NULL, '2024-10-22 14:16:00'),
('t8cWG7', 'http://example.com/api/v1/resource?uid=t8cWG7&timestamp=1729274357&token=OSZgLFjgGg7tflq', 0, NULL, '2024-10-22 14:16:00'),
('VAZp7o', 'http://example.com/api/v1/resource?uid=VAZp7o&timestamp=1729274350&token=upaEjcEGe2Ku5SL', 0, NULL, '2024-10-22 14:16:00'),
('VVNpQm', 'http://example.com/api/v1/resource?uid=VVNpQm&timestamp=1729019912&token=DTfvp3RkvR56tQV', 1, NULL, '2024-10-22 14:16:00'),
('w4GHbT', 'http://example.com/api/v1/resource?uid=w4GHbT&timestamp=1729630142&token=Ajo3dB8HWOymku0', 0, NULL, '2024-10-22 14:49:02'),
('wg5DyR', 'http://example.com/api/v1/resource?uid=wg5DyR&timestamp=1729888366&token=XeDVSNy1ubgsxZs', 1, '2024-10-25', '2024-10-25 14:32:46'),
('XKFnuw', 'http://example.com/api/v1/resource?uid=XKFnuw&timestamp=1729721486&token=MqqAAgh1MSRg7QA', 1, '2024-10-28', '2024-10-23 16:11:26'),
('xrJUj2', 'http://example.com/api/v1/resource?uid=xrJUj2&timestamp=1729627812&token=XzQpax4C20m3JWS', 0, NULL, '2024-10-22 14:16:00'),
('y5wH2z', 'http://example.com/api/v1/resource?uid=y5wH2z&timestamp=1729294321&token=20IQWsgk61ztV6Y', 0, NULL, '2024-10-22 14:16:00'),
('ZIhhHv', 'http://example.com/api/v1/resource?uid=ZIhhHv&timestamp=1729628325&token=EXETLZtEYD8J9DR', 0, NULL, '2024-10-22 14:18:45');

-- --------------------------------------------------------

--
-- Estructura de tabla para la tabla `usuarios`
--

CREATE TABLE `usuarios` (
  `Email` varchar(255) NOT NULL,
  `Password` varchar(128) NOT NULL,
  `Nombre` varchar(64) NOT NULL,
  `Direccion` varchar(128) DEFAULT NULL,
  `Telefono` varchar(16) DEFAULT NULL,
  `Usertype` varchar(16) NOT NULL DEFAULT 'Cliente',
  `Status` tinyint(1) NOT NULL DEFAULT 1,
  `StatusEmail` tinyint(1) NOT NULL DEFAULT 0,
  `StatusDireccion` tinyint(1) NOT NULL DEFAULT 0,
  `StatusTelefono` tinyint(1) NOT NULL DEFAULT 0,
  `CreatedAt` datetime NOT NULL DEFAULT current_timestamp(),
  `UpdatedAt` datetime DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  `DeletedAt` datetime DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Volcado de datos para la tabla `usuarios`
--

INSERT INTO `usuarios` (`Email`, `Password`, `Nombre`, `Direccion`, `Telefono`, `Usertype`, `Status`, `StatusEmail`, `StatusDireccion`, `StatusTelefono`, `CreatedAt`, `UpdatedAt`, `DeletedAt`) VALUES
('bob@gmail.com', '123', 'bob', 'Dinamarca #16', '4921234567', 'Cliente', 1, 0, 0, 0, '2024-09-26 00:24:24', '2024-09-26 00:24:24', NULL),
('danicerros12@gmail.com', '$2a$10$tIUwqcrxdH7uRK3ucrAzPe3VnrP/.nVDOLl6aZ8osF0OUyl6fJgMS', 'Daniel Cerros', 'Calle Falsa 24', '1231231231', 'Veterinario', 1, 0, 0, 0, '2024-10-25 14:33:49', '2024-10-25 14:33:49', NULL),
('danicerros14@gmail.com', '$2a$10$7Ez6AsjbUHxnU67a5OWTUe/45WXwhcG5ZaQ78ZA7QDH1z.LnIFa6C', 'Daniel Cerros', 'Calle Falsa 42', '1231231231', 'Cliente', 1, 0, 0, 0, '2024-10-25 17:34:18', '2024-10-25 17:34:18', NULL),
('danicerros@gmail.com', '$2a$10$tdTtfvhsnhO.f1e/JTFAhOZ1PyakZzlKJw1oxr0gQRjWdnwckF6v.', 'Daniel Cerros', 'calle falsa 23', '4922916105', 'Cliente', 0, 0, 0, 0, '2024-10-22 17:28:29', '2024-10-22 17:28:29', NULL),
('danielcerros12@gmail.com', '$2a$10$IOnckSlPuNo92tQzxnffg.7MFz3Sgq4F6/xAcrnlgI4g8G0bLbMHS', 'Daniel Cerros', 'Calle Falsa 13', '1231231231', 'Cliente', 1, 0, 0, 0, '2024-10-25 14:32:18', '2024-10-25 14:32:18', NULL),
('danielcerros2@outlook.com', '$2a$10$aREwrtQbr8tRDXwSS.xD.ushROX1nNkK8aTdKesWWtL9wrWEGlpcW', 'Gilberto Montiel', 'calle falsa 32', '1231231231', 'Veterinario', 1, 0, 0, 0, '2024-10-23 13:26:36', '2024-10-23 13:26:36', NULL),
('danielcerros@gmail.com', '$2a$10$JgjEWO9HyE.gF8JsjP8thuHdF5wnaQ/p1pwu9632xTPQciz3sBqxS', 'Daniel Cerros', 'calle fals 32', '4922916105', 'SuperUsuario', 0, 0, 0, 0, '2024-10-22 17:36:40', '2024-10-22 17:37:22', NULL),
('rodrigoperez@gmail.com', '$2a$10$kFvlrZhqDRLOAP5Zw3nUNOaaouJ6oDyKvkGcgR8/6mMNhJJ0.exSa', 'Admin', 'Calle falsa 25', '1234567890', 'Veterinario', 1, 0, 0, 0, '2024-09-26 01:55:32', '2024-10-25 17:35:54', NULL),
('rogo.marin9@gmail.com', '123', 'ruperto', 'Dinamarca #16', '4921234567', 'Cliente', 1, 0, 0, 0, '2024-09-25 23:24:08', '2024-09-25 23:24:08', NULL),
('sktlamontiel13@gmail.com', '$2a$10$C1gCHEQJEEkGUAJKXvQTEuMC7wTBzYBbBHFkSR/rzpiVzytFGOA9q', 'Gilberto Montiel', 'Calle Falsa 123', '1231231321', 'Veterinario', 1, 0, 0, 0, '2024-10-25 17:37:37', '2024-10-25 17:37:37', NULL),
('sktlamontiel23@gmail.com', '$2a$10$HEepm/HrsGgwm4YHfcKfuehVXoYzcyWSez1atx8xQ5jKauZWTHaBi', 'Daniel Cerros', 'calle falsa', '1231231221', 'Cliente', 1, 0, 0, 0, '2024-10-23 17:26:39', '2024-10-23 17:26:39', NULL),
('sktlamontiel2@gmail.com', '$2a$10$JKSYtSPzyBE5KjuGOg/yzOiQuISQ2.dJd2BbuKVdl/bdh7Nl6/pZm', 'Gilberto Montiel', 'Leibinits 4', '4581283334', 'Cliente', 1, 0, 0, 0, '2024-10-15 13:09:38', '2024-10-15 13:09:38', NULL),
('sktlamontiel2@outlook.com', '$2a$10$9N9D0KVUxR5EnBgTX9gEb.dOJJmAcypshvZPKMWTj4GrnfS7trZYS', 'Daniel Cerros', 'Lebinits 4', '4581283334', 'SuperUsuario', 1, 0, 0, 0, '2024-10-15 13:17:31', '2024-10-22 17:19:03', NULL),
('sktlamontiel3@gmail.com', '$2a$10$0kFUiaOGsaBqmHzUUlpeKOy1nEnpuPiti6QmqIPFBZ8r5sDvh1Wcq', 'Daniel Cerros', 'Calle Falsa 24', '4581283334', 'Cliente', 1, 0, 0, 0, '2024-10-18 17:28:21', '2024-10-18 17:28:21', NULL),
('sktlamontiel3@outlook.com', '$2a$10$idJBySddsVtLRvQFOdbijuQztoNLHtKwW6IIL8xz2sAgRv0d1c7U.', 'Gilberto Montiel', 'Leibinits 4', '4581283334', 'Cliente', 1, 0, 0, 0, '2024-10-16 13:13:16', '2024-10-16 13:13:16', NULL),
('sktlamontiel@gmail.com', '$2a$10$nzCcJmvqiwsFBZzdJyl8Euz351nw2k6VN2M7vT8ZP7SSGWB2zABj2', 'Gilberto Montiel', 'Leibinits 4', '4581283334', 'SuperUsuario', 1, 0, 0, 0, '2024-10-14 13:42:20', '2024-10-14 13:42:56', NULL),
('sktlamontiel@outlook.com', '$2a$10$XcvXXvfB6PfHaQIfBBvuGe4SRQmscC8u29GQtetgx5Pzn6hoyp50y', 'Daniel Cerros', 'calle 2 89', '4922916105', 'Cliente', 1, 0, 0, 0, '2024-10-02 18:19:10', '2024-10-25 17:11:53', NULL),
('tonatiuh.mitl@gmail.com', '$2a$10$FznwD4VRdNlDHzwn5pTEVeNTX5KCSD1hkdSssekOzl7yJ/Rmb5zfi', 'Tonatiuh Enciso', 'GDL', '3314795456', 'Cliente', 1, 0, 0, 0, '2024-09-26 13:41:24', '2024-09-26 13:41:24', NULL);

--
-- Índices para tablas volcadas
--

--
-- Indices de la tabla `mascotas`
--
ALTER TABLE `mascotas`
  ADD PRIMARY KEY (`UID`),
  ADD KEY `Mascotas` (`Email`);

--
-- Indices de la tabla `tags`
--
ALTER TABLE `tags`
  ADD PRIMARY KEY (`UID`);

--
-- Indices de la tabla `usuarios`
--
ALTER TABLE `usuarios`
  ADD PRIMARY KEY (`Email`);

--
-- Restricciones para tablas volcadas
--

--
-- Filtros para la tabla `mascotas`
--
ALTER TABLE `mascotas`
  ADD CONSTRAINT `Mascotas` FOREIGN KEY (`Email`) REFERENCES `usuarios` (`Email`),
  ADD CONSTRAINT `uid` FOREIGN KEY (`UID`) REFERENCES `tags` (`UID`) ON UPDATE CASCADE;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
