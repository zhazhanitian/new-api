# 8. hy-3d-express 文生默认

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 10:34:56  |  模型：`hy-3d-express`  |  档位：文生默认，预估 15 积分

### 调用参数
```json
{
  "model": "hy-3d-express",
  "metadata": {
    "prompt": "一只卡通小猫",
    "file_format": "glb"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 一只卡通小猫 | 本用例计价相关参数 |
| images | 未传 | 本用例计价相关参数 |
| enable_pbr | 未传 | 本用例计价相关参数 |
| file_format | glb | 本用例计价相关参数 |
| 预估积分 | 15 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **123,300** |
| 预期预扣 USD | $0.2466 |
| 预期预扣 RMB | ¥1.800180 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 5.10s |
| task_id | `task_u6lfUhuAbgWzWy3BuhAQKCIs5wov2SB5` |
| request_id | 202612300234561346840008268d9d6TV4qDJxo |

```json
{
  "model": "hy-3d-express",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_u6lfUhuAbgWzWy3BuhAQKCIs5wov2SB5"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 123,300 | 1.800180 |
| 消费日志 Quota | 123,300 | 1.800180 |
| **预扣金额** | **123,300** | **¥1.800180** |
| 预期扣减 | 123,300 | ¥1.800180 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 9 |
| 完成耗时 | 64.4s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 15 |
| 上游实际积分 | 15 |

**模型文件**: glb: https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3drapid/output/1403774628/7e1bc0f5-66de-4cf6-9e62-c58d7b6dea33_0.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 123,300 | ¥1.800180 |
| 平台记录最终消费 | 123,300 | **¥1.800180** |
| 按实际用量应付 | 123,300 | ¥1.800180 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798598172,
  "created_at": 1798598172,
  "data": [
    {
      "preview_image_url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/%2F3drapid/output/1403774628/preview_7e1bc0f5-66de-4cf6-9e62-c58d7b6dea33_0.png",
      "type": "glb",
      "url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3drapid/output/1403774628/7e1bc0f5-66de-4cf6-9e62-c58d7b6dea33_0.glb"
    }
  ],
  "object": "3d_job",
  "request_id": "5381c6d2-d92d-4057-bb9d-e3f0171055a7",
  "result_credit_consumed": 15,
  "result_credit_details": "{\"base\":15}",
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_u6lfUhuAbgWzWy3BuhAQKCIs5wov2SB5",
  "object": "3d.generation",
  "model": "hy-3d-express",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3drapid/output/1403774628/7e1bc0f5-66de-4cf6-9e62-c58d7b6dea33_0.glb",
      "format": "glb",
      "preview_url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/%2F3drapid/output/1403774628/preview_7e1bc0f5-66de-4cf6-9e62-c58d7b6dea33_0.png"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 15
  },
  "amount": "1.800180",
  "created_at": 1798598172,
  "submit_time": 1798598101,
  "finish_time": 1798598171
}
```

### 消费日志
```json
[
  {
    "id": 4263,
    "user_id": 1,
    "created_at": 1798598101,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 15.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "hy-3d-express",
    "quota": 123300,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300234561346840008268d9d6TV4qDJxo",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
