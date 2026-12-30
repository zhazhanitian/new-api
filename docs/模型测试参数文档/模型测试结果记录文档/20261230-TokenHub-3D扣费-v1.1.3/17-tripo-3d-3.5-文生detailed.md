# 17. tripo-3d-3.5 文生detailed

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:44:07  |  模型：`tripo-3d-3.5`  |  档位：quality_level=detailed，预估 55 积分

### 调用参数
```json
{
  "model": "tripo-3d-3.5",
  "metadata": {
    "prompt": "一只可爱的小猫",
    "quality_level": "detailed"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 一只可爱的小猫 | 本用例计价相关参数 |
| images | 未传 | 本用例计价相关参数 |
| geometry_only | 未传 | 本用例计价相关参数 |
| quality_level | detailed | 本用例计价相关参数 |
| 预估积分 | 55 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **263,670** |
| 预期预扣 USD | $0.5273 |
| 预期预扣 RMB | ¥3.849582 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.40s |
| task_id | `task_11sg7iSf66jbyEACIVt1R9RFQpD8PONh` |
| request_id | 202612300344077758160008268d9d6oXGfFKCu |

```json
{
  "model": "tripo-3d-3.5",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_11sg7iSf66jbyEACIVt1R9RFQpD8PONh"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 263,670 | 3.849582 |
| 消费日志 Quota | 263,670 | 3.849582 |
| **预扣金额** | **263,670** | **¥3.849582** |
| 预期扣减 | 263,670 | ¥3.849582 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 21 |
| 完成耗时 | 160.3s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 40 |
| 上游实际积分 | 40 |

**模型文件**: glb: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/e88ce037-3fbb-4093-93dc-15c9a61b16a7.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 263,670 | ¥3.849582 |
| 平台记录最终消费 | 191,780 | **¥2.799988** |
| 按实际用量应付 | 191,780 | ¥2.799988 |
| 差额 | — | -¥1.049594（退还） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798602401,
  "created_at": 1798602401,
  "credits_consumed": 40,
  "id": "deb812e5-c146-4aa1-b64e-ab0a0fe6a318",
  "input": {
    "delight": false,
    "export_uv": true,
    "geometry_quality": "standard",
    "model_version": "v3.5-20261108",
    "pbr": true,
    "prompt": "一只可爱的小猫",
    "texture": true,
    "texture_alignment": "geometry",
    "texture_version": "v3.5-20260815",
    "upscale": false
  },
  "output": {
    "generated_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/e88ce037-3fbb-4093-93dc-15c9a61b16a7_generated.jpeg",
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/e88ce037-3fbb-4093-93dc-15c9a61b16a7.glb",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/e88ce037-3fbb-4093-93dc-15c9a61b16a7_rendered.webp",
    "type": "text_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_11sg7iSf66jbyEACIVt1R9RFQpD8PONh",
  "object": "3d.generation",
  "model": "tripo-3d-3.5",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/e88ce037-3fbb-4093-93dc-15c9a61b16a7.glb",
      "format": "glb",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/e88ce037-3fbb-4093-93dc-15c9a61b16a7_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 40
  },
  "amount": "2.799988",
  "created_at": 1798602401,
  "submit_time": 1798602248,
  "finish_time": 1798602401
}
```

### 消费日志
```json
[
  {
    "id": 4288,
    "user_id": 1,
    "created_at": 1798602248,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 55.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.5",
    "quota": 263670,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300344077758160008268d9d6oXGfFKCu",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4289,
    "user_id": 1,
    "created_at": 1798602401,
    "type": 6,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.5",
    "quota": 71890,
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
    "other": "{\"actual_quota\":191780,\"credits\":55,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":263670,\"task_id\":\"task_11sg7iSf66jbyEACIVt1R9RFQpD8PONh\"}"
  }
]
```
