-- MySQLのDDLは暗黙コミットするためV1と分離し、教材とカードは一括で確定する。
START TRANSACTION;
INSERT INTO books (user_id, shared_key, book_name) VALUES (NULL, 'starter-en-ja', '基本英単語');
SET @starter_book_id = LAST_INSERT_ID();
INSERT INTO words (book_id, card_key, word, translated_word) VALUES
(@starter_book_id, 'apple', 'apple', 'りんご'),
(@starter_book_id, 'water', 'water', '水'),
(@starter_book_id, 'bread', 'bread', 'パン'),
(@starter_book_id, 'milk', 'milk', '牛乳'),
(@starter_book_id, 'book', 'book', '本'),
(@starter_book_id, 'chair', 'chair', 'いす'),
(@starter_book_id, 'window', 'window', '窓'),
(@starter_book_id, 'morning', 'morning', '朝'),
(@starter_book_id, 'school', 'school', '学校'),
(@starter_book_id, 'friend', 'friend', '友だち'),
(@starter_book_id, 'walk', 'walk', '歩く'),
(@starter_book_id, 'listen', 'listen', '聞く');
COMMIT;
