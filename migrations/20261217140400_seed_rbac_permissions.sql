-- +goose Up
INSERT INTO roles (name, description)
VALUES ('admin', 'Full access to AuthForge role and permission management')
ON CONFLICT (name) DO NOTHING;

INSERT INTO permissions (name, description) VALUES
    ('rbac.roles.read', 'List roles'),
    ('rbac.roles.create', 'Create roles'),
    ('rbac.permissions.read', 'List permissions'),
    ('rbac.permissions.create', 'Create permissions'),
    ('rbac.users.roles.read', 'View roles assigned to users'),
    ('rbac.users.roles.assign', 'Assign or remove roles from users'),
    ('rbac.roles.permissions.read', 'View permissions assigned to roles'),
    ('rbac.users.permissions.read', 'View effective permissions for users'),
    ('rbac.roles.permissions.assign', 'Assign or remove permissions from roles')
ON CONFLICT (name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles
CROSS JOIN permissions
WHERE roles.name = 'admin'
  AND permissions.name IN (
      'rbac.roles.read',
      'rbac.roles.create',
      'rbac.permissions.read',
      'rbac.permissions.create',
      'rbac.users.roles.read',
      'rbac.users.roles.assign',
      'rbac.roles.permissions.read',
      'rbac.users.permissions.read',
      'rbac.roles.permissions.assign'
  )
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
WHERE role_id = (SELECT id FROM roles WHERE name = 'admin')
  AND permission_id IN (
      SELECT id
      FROM permissions
      WHERE name IN (
          'rbac.roles.read',
          'rbac.roles.create',
          'rbac.permissions.read',
          'rbac.permissions.create',
          'rbac.users.roles.read',
          'rbac.users.roles.assign',
          'rbac.roles.permissions.read',
          'rbac.users.permissions.read',
          'rbac.roles.permissions.assign'
      )
  );

DELETE FROM permissions
WHERE name IN (
    'rbac.roles.read',
    'rbac.roles.create',
    'rbac.permissions.read',
    'rbac.permissions.create',
    'rbac.users.roles.read',
    'rbac.users.roles.assign',
    'rbac.roles.permissions.read',
    'rbac.users.permissions.read',
    'rbac.roles.permissions.assign'
);

DELETE FROM roles
WHERE name = 'admin'
  AND NOT EXISTS (SELECT 1 FROM user_roles WHERE role_id = roles.id);
