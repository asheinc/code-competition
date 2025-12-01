<?php
$host = 'db';
$db   = getenv('MYSQL_DATABASE') ?: 'mydatabase';
$user = getenv('MYSQL_USER') ?: 'user';
$pass = getenv('MYSQL_PASSWORD') ?: 'password';
$charset = 'utf8mb4';

$dsn = "mysql:host=$host;dbname=$db;charset=$charset";
$options = [
    PDO::ATTR_ERRMODE            => PDO::ERRMODE_EXCEPTION,
    PDO::ATTR_DEFAULT_FETCH_MODE => PDO::FETCH_ASSOC,
    PDO::ATTR_EMULATE_PREPARES   => false,
];

header('Content-Type: application/json');

try {
     $pdo = new PDO($dsn, $user, $pass, $options);
     
     $stmt = $pdo->query('SELECT VERSION() AS version');
     $result = $stmt->fetch();
     
     echo json_encode([
         "status" => "success",
         "message" => "Database connection and query successful!",
         "db_version" => $result['version']
     ]);

} catch (\PDOException $e) {
     echo json_encode([
         "status" => "error",
         "message" => "Database connection failed.",
         "error" => $e->getMessage()
     ]);
}
?>