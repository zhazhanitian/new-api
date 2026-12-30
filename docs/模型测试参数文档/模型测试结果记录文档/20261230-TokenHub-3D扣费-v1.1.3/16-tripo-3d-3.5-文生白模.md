# 16. tripo-3d-3.5 文生白模

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:41:01  |  模型：`tripo-3d-3.5`  |  档位：geometry_only=true，预估 30 积分

### 调用参数
```json
{
  "model": "tripo-3d-3.5",
  "metadata": {
    "prompt": "一只可爱的小猫",
    "geometry_only": true
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 一只可爱的小猫 | 本用例计价相关参数 |
| images | 未传 | 本用例计价相关参数 |
| geometry_only | true | 本用例计价相关参数 |
| quality_level | 未传 | 本用例计价相关参数 |
| 预估积分 | 30 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **143,820** |
| 预期预扣 USD | $0.2876 |
| 预期预扣 RMB | ¥2.099772 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.41s |
| task_id | `task_k6hYBcUZO2HmflfLrdy469DMKhypbUvg` |
| request_id | 202612300341013441850008268d9d6mN6DGirL |

```json
{
  "model": "tripo-3d-3.5",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_k6hYBcUZO2HmflfLrdy469DMKhypbUvg"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 143,820 | 2.099772 |
| 消费日志 Quota | 143,820 | 2.099772 |
| **预扣金额** | **143,820** | **¥2.099772** |
| 预期扣减 | 143,820 | ¥2.099772 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 24 |
| 完成耗时 | 184.2s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 30 |
| 上游实际积分 | 30 |

**模型文件**: glb: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/97baaeeb-24e6-4515-ba54-53258757a55e.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 143,820 | ¥2.099772 |
| 平台记录最终消费 | 143,835 | **¥2.099991** |
| 按实际用量应付 | 143,835 | ¥2.099991 |
| 差额 | — | +¥0.000219（补扣） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798602238,
  "created_at": 1798602238,
  "credits_consumed": 30,
  "id": "16c2a745-588c-4572-9b6e-543640ba68e3",
  "input": {
    "delight": false,
    "export_uv": true,
    "geometry_quality": "standard",
    "model_version": "v3.5-20261108",
    "pbr": false,
    "prompt": "一只可爱的小猫",
    "texture": false,
    "texture_alignment": "geometry",
    "texture_version": "v3.5-20260815",
    "upscale": false
  },
  "output": {
    "generated_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/97baaeeb-24e6-4515-ba54-53258757a55e_generated.jpeg",
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/97baaeeb-24e6-4515-ba54-53258757a55e.glb",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/97baaeeb-24e6-4515-ba54-53258757a55e_rendered.webp",
    "type": "text_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_k6hYBcUZO2HmflfLrdy469DMKhypbUvg",
  "object": "3d.generation",
  "model": "tripo-3d-3.5",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/97baaeeb-24e6-4515-ba54-53258757a55e.glb",
      "format": "glb",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/97baaeeb-24e6-4515-ba54-53258757a55e_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 30
  },
  "amount": "2.099991",
  "created_at": 1798602238,
  "submit_time": 1798602061,
  "finish_time": 1798602237
}
```

### 消费日志
```json
[
  {
    "id": 4286,
    "user_id": 1,
    "created_at": 1798602061,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 30.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.5",
    "quota": 143820,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300341013441850008268d9d6mN6DGirL",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4287,
    "user_id": 1,
    "created_at": 1798602238,
    "type": 2,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.5",
    "quota": 15,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "",
    "other": "{\"actual_quota\":143835,\"credits\":30,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":143820,\"task_id\":\"task_k6hYBcUZO2HmflfLrdy469DMKhypbUvg\"}"
  }
]
```
