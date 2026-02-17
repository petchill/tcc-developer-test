CREATE DATABASE test_db

USE test_db

CREATE TABLE question (
    id INT IDENTITY(1,1) PRIMARY KEY,
    question_text VARCHAR(255) NOT NULL, 
    answer_1 VARCHAR(255) NOT NULL,
    answer_2 VARCHAR(255) NOT NULL,
    answer_3 VARCHAR(255) NOT NULL,
    answer_4 VARCHAR(255) NOT NULL
);