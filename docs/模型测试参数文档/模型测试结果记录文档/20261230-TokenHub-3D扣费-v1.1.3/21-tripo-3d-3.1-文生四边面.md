# 21. tripo-3d-3.1 文生四边面

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:53:21  |  模型：`tripo-3d-3.1`  |  档位：polygon_type=quadrilateral，预估 25 积分

### 调用参数
```json
{
  "model": "tripo-3d-3.1",
  "metadata": {
    "prompt": "一只可爱的小猫",
    "polygon_type": "quadrilateral"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 一只可爱的小猫 | 本用例计价相关参数 |
| images | 未传 | 本用例计价相关参数 |
| geometry_only | 未传 | 本用例计价相关参数 |
| polygon_type | quadrilateral | 本用例计价相关参数 |
| 预估积分 | 25 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **119,850** |
| 预期预扣 USD | $0.2397 |
| 预期预扣 RMB | ¥1.749810 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.46s |
| task_id | `task_xHDygmG0DOuyssT9bgYeRAVlTe0D6H1t` |
| request_id | 202612300353219818170008268d9d694xT2EGP |

```json
{
  "model": "tripo-3d-3.1",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_xHDygmG0DOuyssT9bgYeRAVlTe0D6H1t"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 119,850 | 1.749810 |
| 消费日志 Quota | 119,850 | 1.749810 |
| **预扣金额** | **119,850** | **¥1.749810** |
| 预期扣减 | 119,850 | ¥1.749810 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 15 |
| 完成耗时 | 112.1s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 25 |
| 上游实际积分 | 25 |

**模型文件**: fbx: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/18cf20ee-dce5-428a-93ab-3cf19cda3389.fbx

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 119,850 | ¥1.749810 |
| 平台记录最终消费 | 119,862 | **¥1.749985** |
| 按实际用量应付 | 119,862 | ¥1.749985 |
| 差额 | — | +¥0.000175（补扣） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798602906,
  "created_at": 1798602906,
  "credits_consumed": 25,
  "id": "16b521bc-a699-433d-abaf-c13bc45216f9",
  "input": {
    "delight": false,
    "export_uv": true,
    "geometry_quality": "standard",
    "model_version": "v3.1-20260211",
    "pbr": true,
    "prompt": "一只可爱的小猫",
    "quad": true,
    "texture": true,
    "texture_alignment": "geometry",
    "texture_version": "v3.5-20260815"
  },
  "output": {
    "generated_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/18cf20ee-dce5-428a-93ab-3cf19cda3389_generated.jpeg",
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/18cf20ee-dce5-428a-93ab-3cf19cda3389.fbx",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/18cf20ee-dce5-428a-93ab-3cf19cda3389_rendered.webp",
    "type": "text_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_xHDygmG0DOuyssT9bgYeRAVlTe0D6H1t",
  "object": "3d.generation",
  "model": "tripo-3d-3.1",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/18cf20ee-dce5-428a-93ab-3cf19cda3389.fbx",
      "format": "fbx",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/18cf20ee-dce5-428a-93ab-3cf19cda3389_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 25
  },
  "amount": "1.749985",
  "created_at": 1798602906,
  "submit_time": 1798602802,
  "finish_time": 1798602906
}
```

### 消费日志
```json
[
  {
    "id": 4296,
    "user_id": 1,
    "created_at": 1798602802,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 25.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.1",
    "quota": 119850,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300353219818170008268d9d694xT2EGP",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4297,
    "user_id": 1,
    "created_at": 1798602906,
    "type": 2,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.1",
    "quota": 12,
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
    "other": "{\"actual_quota\":119862,\"credits\":25,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":119850,\"task_id\":\"task_xHDygmG0DOuyssT9bgYeRAVlTe0D6H1t\"}"
  }
]
```
