-- v1.1.3 TokenHub 3D 模型配置。生产更新后对 PostgreSQL 执行一次即可。
-- 可重复执行：已有模型、价格、表达式、渠道密钥不会被覆盖。
-- 执行后把 TokenHub 渠道密钥 REPLACE_ME_TOKENHUB_API_KEY 改成真实 API Key。

BEGIN;

-- 供应商：没有才新建
INSERT INTO vendors (name, description, icon, status, created_time, updated_time)
SELECT v.name, v.description, v.icon, 1, EXTRACT(EPOCH FROM NOW())::bigint, EXTRACT(EPOCH FROM NOW())::bigint
FROM (
  VALUES
    ('Tripo', 'Tripo 3D 生成模型', 'Tripo.Color')
) AS v(name, description, icon)
WHERE NOT EXISTS (
  SELECT 1 FROM vendors WHERE vendors.name = v.name AND vendors.deleted_at IS NULL
);

-- 15 个新模型：没有才新建
INSERT INTO models (
  model_name, description, icon, tags, vendor_id, endpoints,
  status, sync_official, created_time, updated_time, name_rule
)
SELECT
  m.model_name,
  m.description,
  m.icon,
  m.tags,
  vendors.id,
  '{"3d-generation":{"path":"/v1/3d/generations","method":"POST"}}',
  1,
  1,
  EXTRACT(EPOCH FROM NOW())::bigint,
  EXTRACT(EPOCH FROM NOW())::bigint,
  0
FROM (
  VALUES
    ('hy-3d-3.6', '腾讯', 'Hunyuan.Color', '3D,文生3D,图生3D', '混元生3D 3.6，根据文本或图片生成高精度 3D 模型，支持多视角、PBR 材质和自定义面数。'),
    ('hy-3d-3.6-flash', '腾讯', 'Hunyuan.Color', '3D,文生3D,图生3D', '混元生3D 3.6 快速版，根据文本或图片快速生成 3D 模型，兼顾纹理质量和结构精度。'),
    ('hy-3d-express', '腾讯', 'Hunyuan.Color', '3D,文生3D,图生3D', '混元生3D 极速版，根据文本或单张图片快速生成 3D 模型，适合对生成时长要求较高的场景。'),
    ('hy-3d-polygen-image', '腾讯', 'Hunyuan.Color', '3D,图生3D', '混元生3D 图生低模，根据图片生成低面片、布线更规整的 3D 模型。'),
    ('hy-3d-polygen-image-3.0', '腾讯', 'Hunyuan.Color', '3D,图生3D', '混元生3D 图生低模 3.0，根据图片生成面数精简、拓扑规整的低模 3D 模型。'),
    ('hy-3d-polygen-flash-image-3.0', '腾讯', 'Hunyuan.Color', '3D,图生3D', '混元生3D 图生低模极速版，根据图片快速生成低面片 3D 模型，并优化网格布线。'),
    ('miora-3d-t1', '腾讯', 'Hunyuan.Color', '3D,文生3D,图生3D', 'Miora 3D T1，根据文本或图片快速生成带纹理或白模的 3D 资产。'),
    ('miora-3d-1.2', '腾讯', 'Hunyuan.Color', '3D,文生3D,图生3D', 'Miora 3D 1.2，根据文本或图片生成高质量 3D 资产，细节表现优于首发版本。'),
    ('tripo-3d-3.5', 'Tripo', 'Tripo.Color', '3D,文生3D,图生3D', 'Tripo 3D 3.5，支持文生 3D、图生 3D 和多图生 3D，可生成高面数模型。'),
    ('tripo-3d-3.1', 'Tripo', 'Tripo.Color', '3D,文生3D,图生3D', 'Tripo 3D 3.1，高保真 3D 生成，支持最高约 200 万面，可用于文生、图生和多视图。'),
    ('tripo-3d-p1', 'Tripo', 'Tripo.Color', '3D,文生3D,图生3D', 'Tripo 3D P1，在较低面数下仍能生成精细几何，适合文生 3D、图生 3D 和多视图。'),
    ('tripo-3d-p2', 'Tripo', 'Tripo.Color', '3D,文生3D,图生3D', 'Tripo 3D P2，面向高质量资产，支持原生四边面和更高面数，适合角色、机械等后续编辑。'),
    ('hi3d-3.0', '数美', 'Higress.Color', '3D,图生3D', 'Hi3D 3.0，根据 1 至 4 张图片生成高精度 3D 模型，支持多视图、PBR 和自定义面数。'),
    ('hi3d-2.1', '数美', 'Higress.Color', '3D,图生3D', 'Hi3D 2.1，根据 1 至 4 张图片生成 3D 模型，支持多视图、PBR 和自定义面数。'),
    ('rodin-gen-3d-2.5', '影眸', 'Hyperbolic.Color', '3D,文生3D,图生3D', 'Rodin Gen-2.5，根据文本或最多 5 张图片生成高面数 3D 模型，价格随档位和 12K 贴图变化。')
) AS m(model_name, vendor_name, icon, tags, description)
JOIN vendors ON vendors.name = m.vendor_name AND vendors.deleted_at IS NULL
WHERE NOT EXISTS (
  SELECT 1 FROM models WHERE models.model_name = m.model_name AND models.deleted_at IS NULL
);

-- 积分单价：只补缺失的模型，已有价格保持原值。Rodin 不走 ModelPrice。
INSERT INTO options (key, value)
VALUES (
  'ModelPrice',
  '{
    "hy-3d-3.6": 0.01644,
    "hy-3d-3.6-flash": 0.01644,
    "hy-3d-express": 0.01644,
    "hy-3d-polygen-image": 0.01644,
    "hy-3d-polygen-image-3.0": 0.01644,
    "hy-3d-polygen-flash-image-3.0": 0.01644,
    "miora-3d-t1": 0.01644,
    "miora-3d-1.2": 0.01644,
    "tripo-3d-3.5": 0.009589,
    "tripo-3d-3.1": 0.009589,
    "tripo-3d-p1": 0.009589,
    "tripo-3d-p2": 0.009589,
    "hi3d-3.0": 0.020904,
    "hi3d-2.1": 0.020904
  }'
)
ON CONFLICT (key) DO UPDATE
SET value = (
  (
    '{
      "hy-3d-3.6": 0.01644,
      "hy-3d-3.6-flash": 0.01644,
      "hy-3d-express": 0.01644,
      "hy-3d-polygen-image": 0.01644,
      "hy-3d-polygen-image-3.0": 0.01644,
      "hy-3d-polygen-flash-image-3.0": 0.01644,
      "miora-3d-t1": 0.01644,
      "miora-3d-1.2": 0.01644,
      "tripo-3d-3.5": 0.009589,
      "tripo-3d-3.1": 0.009589,
      "tripo-3d-p1": 0.009589,
      "tripo-3d-p2": 0.009589,
      "hi3d-3.0": 0.020904,
      "hi3d-2.1": 0.020904
    }'::jsonb
    || COALESCE(NULLIF(options.value, ''), '{}')::jsonb
  ) - 'rodin-gen-3d-2.5'
)::text;

-- Rodin 四档表达式：没有才写入
INSERT INTO options (key, value)
VALUES ('billing_setting.billing_mode', '{"rodin-gen-3d-2.5":"tiered_expr"}')
ON CONFLICT (key) DO UPDATE
SET value = (
  '{"rodin-gen-3d-2.5":"tiered_expr"}'::jsonb
  || COALESCE(NULLIF(options.value, ''), '{}')::jsonb
)::text;

INSERT INTO options (key, value)
VALUES (
  'billing_setting.billing_expr',
  jsonb_build_object(
    'rodin-gen-3d-2.5',
    $expr$let t = param("metadata.tier");
let q = param("metadata.quality_level");
let tex = param("metadata.texture_mode");
let high = (t == "Gen-2.5-High" || t == "Gen-2.5-Extreme-High" || ((t == nil || t == "") && (q == "high" || q == "extreme-high" || q == "High" || q == "Extreme-High")));
let k12 = (tex == "extreme-high" || tex == "Extreme-High");
k12 ? (high ? tier("High 12K Texture", 2235616) : tier("Low 12K Texture", 1863014)) : (high ? tier("High / Extreme-High", 745205) : tier("Medium / Low / Extreme-Low", 372603))$expr$
  )::text
)
ON CONFLICT (key) DO UPDATE
SET value = (
  jsonb_build_object(
    'rodin-gen-3d-2.5',
    $expr$let t = param("metadata.tier");
let q = param("metadata.quality_level");
let tex = param("metadata.texture_mode");
let high = (t == "Gen-2.5-High" || t == "Gen-2.5-Extreme-High" || ((t == nil || t == "") && (q == "high" || q == "extreme-high" || q == "High" || q == "Extreme-High")));
let k12 = (tex == "extreme-high" || tex == "Extreme-High");
k12 ? (high ? tier("High 12K Texture", 2235616) : tier("Low 12K Texture", 1863014)) : (high ? tier("High / Extreme-High", 745205) : tier("Medium / Low / Extreme-Low", 372603))$expr$
  )
  || COALESCE(NULLIF(options.value, ''), '{}')::jsonb
)::text;

-- 没有 TokenHub 渠道时新建一条，密钥为占位字符串
INSERT INTO channels (
  type, key, status, name, weight, created_time, base_url, models, "group",
  used_quota, priority, auto_ban, channel_info, settings
)
SELECT
  66,
  'REPLACE_ME_TOKENHUB_API_KEY',
  1,
  'TokenHub',
  0,
  EXTRACT(EPOCH FROM NOW())::bigint,
  'https://tokenhub.tencentmaas.com',
  'hy-3d-3.6,hy-3d-3.6-flash,hy-3d-express,hy-3d-polygen-image,hy-3d-polygen-image-3.0,hy-3d-polygen-flash-image-3.0,miora-3d-t1,miora-3d-1.2,tripo-3d-3.5,tripo-3d-3.1,tripo-3d-p1,tripo-3d-p2,hi3d-3.0,hi3d-2.1,rodin-gen-3d-2.5',
  'default',
  0,
  0,
  1,
  '{}'::json,
  ''
WHERE NOT EXISTS (
  SELECT 1 FROM channels WHERE type = 66
);

-- 已有 TokenHub 渠道只补缺失模型名，不改密钥
UPDATE channels
SET models = CASE
  WHEN channels.models IS NULL OR btrim(channels.models) = '' THEN 'hy-3d-3.6,hy-3d-3.6-flash,hy-3d-express,hy-3d-polygen-image,hy-3d-polygen-image-3.0,hy-3d-polygen-flash-image-3.0,miora-3d-t1,miora-3d-1.2,tripo-3d-3.5,tripo-3d-3.1,tripo-3d-p1,tripo-3d-p2,hi3d-3.0,hi3d-2.1,rodin-gen-3d-2.5'
  ELSE channels.models || ',' || missing.models
END
FROM (
  SELECT c.id, string_agg(m.model_name, ',') AS models
  FROM channels c
  CROSS JOIN (
    VALUES
      ('hy-3d-3.6'),
      ('hy-3d-3.6-flash'),
      ('hy-3d-express'),
      ('hy-3d-polygen-image'),
      ('hy-3d-polygen-image-3.0'),
      ('hy-3d-polygen-flash-image-3.0'),
      ('miora-3d-t1'),
      ('miora-3d-1.2'),
      ('tripo-3d-3.5'),
      ('tripo-3d-3.1'),
      ('tripo-3d-p1'),
      ('tripo-3d-p2'),
      ('hi3d-3.0'),
      ('hi3d-2.1'),
      ('rodin-gen-3d-2.5')
  ) AS m(model_name)
  WHERE c.type = 66
    AND (
      c.models IS NULL
      OR btrim(c.models) = ''
      OR NOT (m.model_name = ANY (string_to_array(c.models, ',')))
    )
  GROUP BY c.id
) AS missing
WHERE channels.id = missing.id
  AND missing.models IS NOT NULL;

-- 按渠道分组补 abilities
INSERT INTO abilities ("group", model, channel_id, enabled, priority, weight, tag)
SELECT
  btrim(g.grp),
  btrim(m.model),
  c.id,
  c.status = 1,
  COALESCE(c.priority, 0),
  COALESCE(c.weight, 0),
  c.tag
FROM channels c
CROSS JOIN LATERAL unnest(string_to_array(c.group, ',')) AS g(grp)
CROSS JOIN LATERAL unnest(string_to_array(c.models, ',')) AS m(model)
WHERE c.type = 66
  AND btrim(g.grp) <> ''
  AND btrim(m.model) <> ''
  AND NOT EXISTS (
    SELECT 1
    FROM abilities a
    WHERE a."group" = btrim(g.grp)
      AND a.model = btrim(m.model)
      AND a.channel_id = c.id
  );

COMMIT;
