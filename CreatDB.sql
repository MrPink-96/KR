/*
CREATE DATABASE DB_KW;
Use DB_KW;


CREATE TABLE Users
(
Id_User INT PRIMARY KEY IDENTITY(1,1),
Email NVARCHAR(256) NOT NULL UNIQUE, 
PasswordHash VARCHAR(64) NOT NULL
);

CREATE TABLE Human
(
Id_Human INT PRIMARY KEY IDENTITY(1,1),
Name NVARCHAR(256) NOT NULL,
Sex NVARCHAR(2) NOT NULL
	CHECK (Sex in ('M', 'W')),
Level DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (LEVEL >=0),
Id_User INT FOREIGN KEY REFERENCES Users(Id_User) ON UPDATE CASCADE ON DELETE SET NULL
);

CREATE TABLE Inventory 
(
Id_Inventory INT PRIMARY KEY IDENTITY(1,1),
Id_Human INT FOREIGN KEY REFERENCES Human(Id_Human) ON UPDATE CASCADE ON DELETE CASCADE 
);

CREATE TABLE Clothes 
(
Id_Clothes INT PRIMARY KEY IDENTITY(1,1),
Name NVARCHAR(256) NOT NULL,
Level DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (LEVEL >=0),
Protection_level DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (Protection_level >=0)
);

CREATE TABLE Clothes_in_Inventory 
(
Id_CInv INT PRIMARY KEY IDENTITY(1,1),
Id_Inventory INT FOREIGN KEY REFERENCES Inventory(Id_Inventory) ON UPDATE CASCADE ON DELETE CASCADE,
Id_Clothes INT FOREIGN KEY REFERENCES Clothes(Id_Clothes) ON UPDATE CASCADE ON DELETE CASCADE 
);

CREATE TABLE Weapon 
(
Id_Weapon INT PRIMARY KEY IDENTITY(1,1),
Name NVARCHAR(256) NOT NULL,
Damage DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (Damage >=0),
Level  DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (LEVEL >=0)
);

CREATE TABLE Weapon_in_Inventory 
(
Id_WInv INT PRIMARY KEY IDENTITY(1,1),
Id_Inventory INT FOREIGN KEY REFERENCES Inventory(Id_Inventory) ON UPDATE CASCADE ON DELETE CASCADE,
Id_Weapon INT FOREIGN KEY REFERENCES Weapon(Id_Weapon) ON UPDATE CASCADE ON DELETE CASCADE 
);
 
CREATE TABLE Cat
 (
 Id_Cat INT PRIMARY KEY IDENTITY(1,1),
 Name NVARCHAR(256) NOT NULL,
 Sex NVARCHAR(2) NOT NULL
	CHECK (Sex in ('M', 'W')),
 Colour NVARCHAR(256) NOT NULL,
 Age INT DEFAULT 0 NOT NULL CHECK (Age >=0), 
 Health DECIMAL(10, 3) DEFAULT 100 NOT NULL CHECK (Health >=0),
 Level DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (Level >=0),
 Id_Weapon INT FOREIGN KEY REFERENCES Weapon(Id_Weapon) ON UPDATE CASCADE ON DELETE SET NULL,
 Id_Clothes INT FOREIGN KEY REFERENCES Clothes(Id_Clothes) ON UPDATE CASCADE ON DELETE SET NULL 
 );

CREATE TABLE Humans_Cat
(
Id_HumCat INT PRIMARY KEY IDENTITY(1,1),
Id_Human INT FOREIGN KEY REFERENCES Human(Id_Human) ON UPDATE CASCADE ON DELETE CASCADE, 
Id_Cat INT FOREIGN KEY REFERENCES Cat(Id_Cat) ON UPDATE CASCADE ON DELETE CASCADE
);

CREATE TABLE Abilities
(
Id_Abilities INT PRIMARY KEY IDENTITY(1,1),
Name NVARCHAR(256) NOT NULL,
Damage DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (Damage >=0),
Level DECIMAL(10, 3) DEFAULT 0 NOT NULL CHECK (Level >=0)
);

CREATE TABLE Abilities_Cat
(
 Id_AbCat INT PRIMARY KEY IDENTITY(1,1),
 Id_Cat INT FOREIGN KEY REFERENCES Cat(Id_Cat) ON UPDATE CASCADE ON DELETE CASCADE,
 Id_Abilities INT FOREIGN KEY REFERENCES Abilities(Id_Abilities) ON UPDATE CASCADE ON DELETE CASCADE
);


--------------------------Процедуры---------------------

CREATE PROCEDURE GetUser 
	@Email NVARCHAR(256) = NULL
AS
BEGIN
	IF(@Email IS NOT NULL)
		SELECT * FROM Users WHERE Users.Email = @Email
	ELSE 
		SELECT * FROM Users
END;

GO

CREATE PROCEDURE GetCat
	@Id_User INT = NULL
AS
BEGIN
	IF @Id_User IS NOT NULL AND NOT EXISTS (SELECT 1 FROM Human WHERE Id_User = @Id_User)
    BEGIN
        RETURN;
    END;

	IF(@Id_User IS NOT NULL)
	BEGIN
		Select Cat.Id_Cat, Cat.Name, Cat.Sex, Cat.Colour, Cat.Age, Cat.Health, Cat.Level,
		Clothes.Name AS 'Clothes Name', Clothes.Level AS 'Clothes Level', Clothes.Protection_level AS 'Protection Level',
		Weapon.Name AS 'Weapon Name', Weapon.Damage AS 'Weapon Damage', Weapon.Level AS 'Weapon Level',
		STRING_AGG(Abilities.Name + ' (Урон: ' + CAST(Abilities.Damage AS NVARCHAR(10)) + 
                       ', Уровень: ' + CAST(Abilities.Level AS NVARCHAR(10)) + ')', ', ') AS 'Abilities List'
		From Human
		JOIN Humans_Cat ON Humans_Cat.Id_Human = Human.Id_Human
		JOIN Cat ON Cat.Id_Cat = Humans_Cat.Id_Cat
		LEFT JOIN Clothes ON Clothes.Id_Clothes = Cat.Id_Clothes
		LEFT JOIN Weapon ON Weapon.Id_Weapon = Cat.Id_Weapon
		LEFT JOIN Abilities_Cat ON Abilities_Cat.Id_Cat = Cat.Id_Cat
		LEFT JOIN Abilities ON Abilities.Id_Abilities = Abilities_Cat.Id_Abilities
		WHERE Human.Id_User = @Id_User
		GROUP BY Cat.Id_Cat, Cat.Name, Cat.Sex, Cat.Colour, Cat.Age, Cat.Health, Cat.Level,
		Clothes.Name, Clothes.Level, Clothes.Protection_level,
		Weapon.Name, Weapon.Damage, Weapon.Level
	END
	ELSE
	BEGIN
        Select Cat.Id_Cat, Cat.Name, Cat.Sex, Cat.Colour, Cat.Age, Cat.Health, Cat.Level,
		Clothes.Name AS 'Clothes Name', Clothes.Level AS 'Clothes Level', Clothes.Protection_level AS 'Protection Level',
		Weapon.Name AS 'Weapon Name', Weapon.Damage AS 'Weapon Damage', Weapon.Level AS 'Weapon Level',
		STRING_AGG(Abilities.Name + ' (Урон: ' + CAST(Abilities.Damage AS NVARCHAR(10)) + 
                       ', Уровень: ' + CAST(Abilities.Level AS NVARCHAR(10)) + ')', ', ') AS 'Abilities List'
		From Cat
		LEFT JOIN Clothes ON Clothes.Id_Clothes = Cat.Id_Clothes
		LEFT JOIN Weapon ON Weapon.Id_Weapon = Cat.Id_Weapon
		LEFT JOIN Abilities_Cat ON Abilities_Cat.Id_Cat = Cat.Id_Cat
		LEFT JOIN Abilities ON Abilities.Id_Abilities = Abilities_Cat.Id_Abilities
		GROUP BY Cat.Id_Cat, Cat.Name, Cat.Sex, Cat.Colour, Cat.Age, Cat.Health, Cat.Level,
		Clothes.Name, Clothes.Level, Clothes.Protection_level,
		Weapon.Name, Weapon.Damage, Weapon.Level
	END;
END;

GO

CREATE PROCEDURE GetInventoryClothes
	@Id_User INT = NULL
AS
BEGIN
	IF NOT EXISTS (SELECT 1 FROM Human WHERE Id_User = @Id_User)
    BEGIN
        RAISERROR('Пользователь с таким Id_User не найден.', 16, 1);
        RETURN;
    END;

	SELECT Clothes.Name, Clothes.Level, Clothes.Protection_level AS 'Protection level'
	From Human
	JOIN Inventory ON Inventory.Id_Human = Human.Id_Human
	JOIN Clothes_in_Inventory ON Clothes_in_Inventory.Id_Inventory = Inventory.Id_Inventory
	JOIN Clothes ON Clothes.Id_Clothes = Clothes_in_Inventory.Id_Clothes
	WHERE Human.Id_User = @Id_User;
END;

GO

CREATE PROCEDURE GetInventoryWeapon
	@Id_User INT = NULL
AS
BEGIN
	IF NOT EXISTS (SELECT 1 FROM Human WHERE Id_User = @Id_User)
	BEGIN 
		RAISERROR('Пользователь с таким Id_User не найден.', 16, 1);
		RETURN;
	END;

	SELECT Weapon.Name, Weapon.Level, Weapon.Damage 
	From Human 
	JOIN Inventory ON Inventory.Id_Human = Human.Id_Human
	JOIN Weapon_in_Inventory ON Weapon_in_Inventory.Id_Inventory = Inventory.Id_Inventory
	JOIN Weapon ON Weapon.Id_Weapon = Weapon_in_Inventory.Id_Weapon
	WHERE Human.Id_User = @Id_User;
END;

GO

CREATE PROCEDURE GetClothes
	@Name NVARCHAR(256) = NULL,
	@Id_Clothes INT = NULL
AS
BEGIN
	SELECT Id_Clothes, Name, Level, Protection_level AS 'Protection level'
	FROM Clothes
	WHERE (@Id_Clothes IS NULL OR Clothes.Id_Clothes = @Id_Clothes)
		AND (@Name IS NULL OR Name = @Name);
END;

GO

CREATE PROCEDURE GetWeapon 
	@Name NVARCHAR(256) = NULL,
	@Id_Weapon INT = NULL
AS
BEGIN
	SELECT Id_Weapon, Name, Level, Damage From Weapon 
	WHERE (@Id_Weapon IS NULL OR Weapon.Id_Weapon = @Id_Weapon)
		AND (@Name IS NULL OR Name = @Name);  
END;

GO

CREATE PROCEDURE GetAbilities 
	@Name NVARCHAR(256) = NULL,
	@Id_Abilities INT = NULL
AS
BEGIN
	SELECT Id_Abilities, Name, Level, Damage From Abilities
	WHERE (@Id_Abilities IS NULL OR Abilities.Id_Abilities = @Id_Abilities)
		AND (@Name IS NULL OR Name = @Name);  
END;

----Триггеры----


CREATE TRIGGER HUMAN_INSERT ON HUMAN
AFTER INSERT
AS
BEGIN
    -- Вставляем все id_Human из таблицы INSERTED в таблицу Inventory
    INSERT INTO Inventory (id_Human)
    SELECT id_Human
    FROM inserted;
END;







----Проверка правил
SELECT 
    tc.TABLE_NAME,
    kcu.COLUMN_NAME,
    ccu.TABLE_NAME AS REFERENCED_TABLE_NAME,
    ccu.COLUMN_NAME AS REFERENCED_COLUMN_NAME,
    rc.UPDATE_RULE,
    rc.DELETE_RULE
FROM 
    INFORMATION_SCHEMA.TABLE_CONSTRAINTS AS tc
JOIN 
    INFORMATION_SCHEMA.KEY_COLUMN_USAGE AS kcu
    ON tc.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
JOIN 
    INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS AS rc
    ON tc.CONSTRAINT_NAME = rc.CONSTRAINT_NAME
JOIN 
    INFORMATION_SCHEMA.CONSTRAINT_COLUMN_USAGE AS ccu
    ON ccu.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
WHERE 
    tc.TABLE_NAME = 'Human' AND tc.CONSTRAINT_TYPE = 'FOREIGN KEY';


SELECT name 
FROM sys.foreign_keys 
WHERE parent_object_id = OBJECT_ID('Humans_Cat');

-- Получить информацию об ограничениях (включая уникальные и первичные ключи)
SELECT 
    tc.CONSTRAINT_NAME,
    tc.CONSTRAINT_TYPE,
    ccu.COLUMN_NAME
FROM 
    INFORMATION_SCHEMA.TABLE_CONSTRAINTS AS tc
JOIN 
    INFORMATION_SCHEMA.CONSTRAINT_COLUMN_USAGE AS ccu ON tc.CONSTRAINT_NAME = ccu.CONSTRAINT_NAME
WHERE 
    tc.TABLE_NAME = 'Humans_Cat';  


*/
--Use DB_KW

/*
SELECT Clothes.id_Clothes, Clothes.Name, Clothes.Protection_level As 'Protection_level' FROM Human 
			JOIN Inventory ON Human.id_User = 19
			JOIN Clothes_in_Inventory ON Inventory.id_Inventory = Clothes_in_Inventory.id_Inventory 
			JOIN Clothes ON Clothes_in_Inventory.id_Clothes = Clothes.id_Clothes
		


SELECT Clothes.id_Clothes, Clothes.Name, Clothes.Protection_level As 'Protection_level' FROM Human 
			JOIN Inventory ON Human.id_User = 19
			JOIN Clothes_in_Inventory ON Inventory.id_Inventory = Clothes_in_Inventory.id_Inventory 
			JOIN Clothes ON Clothes_in_Inventory.id_Clothes = Clothes.id_Clothes

SELECT * from Weapon_in_Inventory


DELETE TOP (1) FROM Weapon_in_Inventory
WHERE Id_Weapon = 31


SELECT * from Weapon_in_Inventory	*/


SELECT * from Abilities_Cat

EXEC GetAbilities