-- 为spigcoder用户分配最高权限的初始化脚本
-- 执行前请确保数据库连接正常

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 1. 创建管理员角色
INSERT INTO `sys_roles` (`id`, `parent_id`, `rid`, `role_name`, `status`, `role_key`, `remark`, `create_by`, `update_by`, `created_at`, `updated_at`) 
VALUES (1, 0, 1, '管理员', 1, 'admin', '系统管理员，拥有所有权限', 'system', 'system', NOW(), NOW())
ON DUPLICATE KEY UPDATE 
`role_name` = '管理员',
`status` = 1,
`role_key` = 'admin',
`remark` = '系统管理员，拥有所有权限',
`updated_at` = NOW();

-- 2. 创建或更新spigcoder用户
INSERT INTO `sys_users` (`id`, `uid`, `username`, `nick_name`, `password`, `phone`, `role_id`, `avatar`, `sex`, `email`, `remark`, `status`, `role_ids`, `post_ids`, `create_by`, `update_by`, `created_at`, `updated_at`) 
VALUES (1, 1001, 'spigcoder', 'spigcoder', '$2a$10$7JB720yubVSOfvVWdCnxVeWpF/dATiKYoOvOYb/pxNco.Ovya4Eje', '', 1, '', 0, '', '管理员用户', 1, '1', '', 'system', 'system', NOW(), NOW())
ON DUPLICATE KEY UPDATE 
`role_id` = 1,
`status` = 1,
`role_ids` = '1',
`remark` = '管理员用户',
`updated_at` = NOW();

-- 3. 为管理员角色添加所有API权限（通配符权限）
INSERT INTO `casbin_rule` (`ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) 
VALUES ('p', 'admin', '/*', '*', '', '', '')
ON DUPLICATE KEY UPDATE 
`v0` = 'admin',
`v1` = '/*',
`v2` = '*';

-- 4. 添加用户-角色关系到casbin_rule表
INSERT INTO `casbin_rule` (`ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) 
VALUES ('g', 'spigcoder', 'admin', '', '', '', '')
ON DUPLICATE KEY UPDATE 
`v0` = 'spigcoder',
`v1` = 'admin';

-- 5. 添加一些具体的API权限示例（可选）
INSERT INTO `casbin_rule` (`ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`) VALUES
('p', 'admin', '/v1/user', 'POST', '', '', ''),
('p', 'admin', '/v1/user', 'PUT', '', '', ''),
('p', 'admin', '/v1/user', 'DELETE', '', '', ''),
('p', 'admin', '/v1/user', 'GET', '', '', ''),
('p', 'admin', '/v1/users', 'POST', '', '', ''),
('p', 'admin', '/v1/user/*', 'GET', '', '', ''),
('p', 'admin', '/v1/user/*', 'PUT', '', '', ''),
('p', 'admin', '/v1/user/*', 'DELETE', '', '', ''),
('p', 'admin', '/v1/roles', 'POST', '', '', ''),
('p', 'admin', '/v1/roles', 'PUT', '', '', ''),
('p', 'admin', '/v1/roles', 'DELETE', '', '', ''),
('p', 'admin', '/v1/roles', 'GET', '', '', ''),
('p', 'admin', '/v1/roles/*', '*', '', '', ''),
('p', 'admin', '/v1/picture', '*', '', '', ''),
('p', 'admin', '/v1/picture/*', '*', '', '', ''),
('p', 'admin', '/v1/space', '*', '', '', ''),
('p', 'admin', '/v1/space/*', '*', '', '', '')
ON DUPLICATE KEY UPDATE 
`ptype` = VALUES(`ptype`),
`v0` = VALUES(`v0`),
`v1` = VALUES(`v1`),
`v2` = VALUES(`v2`);

SET FOREIGN_KEY_CHECKS = 1;

-- 执行完成后的说明：
-- 1. spigcoder用户已创建/更新，用户名: spigcoder，默认密码: 123456 (已加密)
-- 2. 该用户被分配了管理员角色(role_id=1)
-- 3. 管理员角色拥有所有API的访问权限
-- 4. 通过Casbin规则实现了细粒度的权限控制
-- 5. 用户可以通过用户名'spigcoder'和密码'123456'登录系统

-- 注意事项：
-- 1. 默认密码为'123456'，建议首次登录后立即修改
-- 2. 如果需要修改密码，请使用bcrypt加密后更新password字段
-- 3. 该脚本使用了ON DUPLICATE KEY UPDATE，可以安全重复执行
-- 4. 执行前请备份数据库