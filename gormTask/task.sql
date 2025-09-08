-- 下面语句基于 MySql 8+ 数据库
create schema gorm_task default character set utf8mb4;
use gorm_task;
create table gorm_task.accounts
(
    id      int auto_increment
        primary key,
    name    varchar(50) null,
    balance decimal     null
);

create table gorm_task.books
(
    id     int auto_increment
        primary key,
    title  varchar(50)   null,
    author varchar(30)   null,
    price  decimal(7, 2) null
);

create table gorm_task.employees
(
    id         int auto_increment
        primary key,
    name       varchar(50)    null,
    department varchar(50)    null,
    salary     decimal(10, 2) null
);

create table gorm_task.students
(
    id    int auto_increment
        primary key,
    name  varchar(50) null,
    age   int         null,
    grade varchar(50) null
);

create table gorm_task.transactions
(
    id              int auto_increment
        primary key,
    from_account_id int     null,
    to_account_id   int     null,
    amount          decimal null
);

create table gorm_task.users
(
    id   bigint unsigned auto_increment
        primary key,
    name longtext null
);

create table gorm_task.posts
(
    id      bigint unsigned auto_increment
        primary key,
    title   longtext        null,
    content longtext        null,
    user_id bigint unsigned null,
    constraint fk_users_posts
        foreign key (user_id) references gorm_task.users (id)
);

create table gorm_task.comments
(
    id      bigint unsigned auto_increment
        primary key,
    content longtext        null,
    post_id bigint unsigned null,
    constraint fk_posts_comments
        foreign key (post_id) references gorm_task.posts (id)
);

-- 初始化数据
insert into students(name, age, grade)
values ('张三', 20, '三年级');
insert into students(name, age, grade)
values ('李四', 19, '三年级');
insert into students(name, age, grade)
values ('王五', 14, '一年级');

insert into accounts(name, balance)
values ('A', 100);
insert into accounts(name, balance)
values ('B', 200);
insert into accounts(name, balance)
values ('C', 300);

insert into employees(name, department, salary)
values ('zhangsan', '技术部', 15000.00);
insert into employees(name, department, salary)
values ('lisi', '技术部', 25000.00);
insert into employees(name, department, salary)
values ('wangwu', '技术部', 35000.00);
insert into employees(name, department, salary)
values ('amber', 'HR', 5000.00);

insert into books(title, author, price)
values ('Go 语言实战', '小马哥', 78.80);
insert into books(title, author, price)
values ('Gin 语言实战', '小李哥', 18.80);
insert into books(title, author, price)
values ('Gorm 语言实战', '小王哥', 58.80);

insert into users(name)
values ('Alice');
insert into users(name)
values ('Bob');
insert into users(name)
values ('Charlie');

insert into posts(title, content, user_id)
values ('web3', 'Content web3', 1);
insert into posts(title, content, user_id)
values ('web3 btc', 'Content web3 btc', 1);
insert into posts(title, content, user_id)
values ('web3 eth', 'Content web3 eth', 2);
insert into posts(title, content, user_id)
values ('web3 solana', 'Content web3 solana', 3);

insert into comments(content, post_id)
values ('Comment 1', 1);
insert into comments(content, post_id)
values ('Comment 2', 1);
insert into comments(content, post_id)
values ('Comment 3', 1);
insert into comments(content, post_id)
values ('Comment 4', 2);
insert into comments(content, post_id)
values ('Comment 5', 3);
insert into comments(content, post_id)
values ('Comment 6', 3);


-- 查询 students 表中所有年龄大于 18 岁的学生信息。
select *
from students t
where t.age > 18;

-- 将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
update students t
set t.grade = '四年级'
where t.name = '张三';

-- 删除 students 表中年龄小于 15 岁的学生记录。
delete
from students t
where t.age < 15;

-- 编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。
-- 在事务中，需要先检查账户 A 的余额是否足够，如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元
-- 并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务。
create procedure transfer(from_account_id int, to_account_id int, amount decimal(10, 2))
begin
    declare from_account_balance decimal(10, 2);

    start transaction;

-- 检查账户 A 的余额是否充足
    select a.balance into from_account_balance from accounts a where id = from_account_id;
    if (from_account_balance < amount) then
        rollback;
    else
        -- 扣除账户 A 的余额
        update accounts set balance = balance - amount where id = from_account_id;

-- 增加账户 B 的余额
        update accounts set balance = balance + amount where id = to_account_id;

-- 记录转账信息到 transactions 表中
        insert into transactions(from_account_id, to_account_id, amount)
        values (from_account_id, to_account_id, amount);

        commit;
    end if;
end;

call transfer(1, 2, 100);
call transfer(1, 2, 1001);