-- Money that is set aside. It counts in the net worth, but not as money to spend.
ALTER TABLE accounts ADD COLUMN savings boolean NOT NULL DEFAULT false;
ALTER TABLE accounts ADD CONSTRAINT accounts_debt_is_not_savings
    CHECK (NOT savings OR type NOT IN ('CREDIT_CARD', 'LOAN'));

-- What the category is about, so that every client shows the same icon. The code knows the list.
ALTER TABLE categories ADD COLUMN icon text NOT NULL DEFAULT 'LABEL';
UPDATE categories SET icon = CASE name
    WHEN 'Food' THEN 'FOOD'
    WHEN 'Transport' THEN 'TRANSPORT'
    WHEN 'Housing' THEN 'HOME'
    WHEN 'Bills' THEN 'BILLS'
    WHEN 'Shopping' THEN 'SHOPPING'
    WHEN 'Health' THEN 'HEALTH'
    WHEN 'Entertainment' THEN 'ENTERTAINMENT'
    WHEN 'Other expenses' THEN 'GIFT'
    WHEN 'Salary' THEN 'WORK'
    WHEN 'Other income' THEN 'MONEY'
    ELSE 'LABEL'
END;
