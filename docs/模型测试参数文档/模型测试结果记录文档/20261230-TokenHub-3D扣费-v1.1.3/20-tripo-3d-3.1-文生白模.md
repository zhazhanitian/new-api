# 20. tripo-3d-3.1 文生白模

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:51:27  |  模型：`tripo-3d-3.1`  |  档位：文生 Geometry，预估 10 积分

### 调用参数
```json
{
  "model": "tripo-3d-3.1",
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
| polygon_type | 未传 | 本用例计价相关参数 |
| 预估积分 | 10 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **47,940** |
| 预期预扣 USD | $0.0959 |
| 预期预扣 RMB | ¥0.699924 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.43s |
| task_id | `task_o7qLoOGg730X88z9vrCNv4jCmmMJlQIV` |
| request_id | 202612300351275453830008268d9d6jo7Xdssf |

```json
{
  "model": "tripo-3d-3.1",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_o7qLoOGg730X88z9vrCNv4jCmmMJlQIV"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 47,940 | 0.699924 |
| 消费日志 Quota | 47,940 | 0.699924 |
| **预扣金额** | **47,940** | **¥0.699924** |
| 预期扣减 | 47,940 | ¥0.699924 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 15 |
| 完成耗时 | 112.2s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 10 |
| 上游实际积分 | 10 |

**模型文件**: glb: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7ad9d940-fd31-4891-a266-d5b61d851613.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 47,940 | ¥0.699924 |
| 平台记录最终消费 | 47,945 | **¥0.699997** |
| 按实际用量应付 | 47,945 | ¥0.699997 |
| 差额 | — | +¥0.000073（补扣） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798602792,
  "created_at": 1798602792,
  "credits_consumed": 10,
  "id": "9591c082-1cf0-4976-b9f8-89cfd96a7510",
  "input": {
    "delight": false,
    "export_uv": true,
    "geometry_quality": "standard",
    "model_version": "v3.1-20260211",
    "pbr": false,
    "prompt": "一只可爱的小猫",
    "texture": false,
    "texture_alignment": "geometry",
    "texture_version": "v3.5-20260815"
  },
  "output": {
    "generated_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7ad9d940-fd31-4891-a266-d5b61d851613_generated.jpeg",
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7ad9d940-fd31-4891-a266-d5b61d851613.glb",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7ad9d940-fd31-4891-a266-d5b61d851613_rendered.webp",
    "type": "text_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_o7qLoOGg730X88z9vrCNv4jCmmMJlQIV",
  "object": "3d.generation",
  "model": "tripo-3d-3.1",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7ad9d940-fd31-4891-a266-d5b61d851613.glb",
      "format": "glb",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/7ad9d940-fd31-4891-a266-d5b61d851613_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 10
  },
  "amount": "0.699997",
  "created_at": 1798602792,
  "submit_time": 1798602687,
  "finish_time": 1798602792
}
```

### 消费日志
```json
[
  {
    "id": 4294,
    "user_id": 1,
    "created_at": 1798602687,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 10.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.1",
    "quota": 47940,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300351275453830008268d9d6jo7Xdssf",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4295,
    "user_id": 1,
    "created_at": 1798602792,
    "type": 2,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.1",
    "quota": 5,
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
    "other": "{\"actual_quota\":47945,\"credits\":10,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":47940,\"task_id\":\"task_o7qLoOGg730X88z9vrCNv4jCmmMJlQIV\"}"
  }
]
```
