# 9. hy-3d-express 文生PBR

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:05:25  |  模型：`hy-3d-express`  |  档位：enable_pbr=true，预估 25 积分

### 调用参数
```json
{
  "model": "hy-3d-express",
  "metadata": {
    "prompt": "一只卡通小猫",
    "enable_pbr": true,
    "file_format": "glb"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 一只卡通小猫 | 本用例计价相关参数 |
| images | 未传 | 本用例计价相关参数 |
| enable_pbr | true | 本用例计价相关参数 |
| file_format | glb | 本用例计价相关参数 |
| 预估积分 | 25 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **205,500** |
| 预期预扣 USD | $0.4110 |
| 预期预扣 RMB | ¥3.000300 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.40s |
| task_id | `task_eoO1IhHl9WBWtOEMLM2Qtd2zIodGOJxW` |
| request_id | 20261230030525861720008268d9d6wNf78grl |

```json
{
  "model": "hy-3d-express",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_eoO1IhHl9WBWtOEMLM2Qtd2zIodGOJxW"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 205,500 | 3.000300 |
| 消费日志 Quota | 205,500 | 3.000300 |
| **预扣金额** | **205,500** | **¥3.000300** |
| 预期扣减 | 205,500 | ¥3.000300 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 13 |
| 完成耗时 | 96.1s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 25 |
| 上游实际积分 | 25 |

**模型文件**: glb: https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3drapid/output/1403774628/4c4febaf-3d7b-4c54-8c41-413012c29683_0.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 205,500 | ¥3.000300 |
| 平台记录最终消费 | 205,500 | **¥3.000300** |
| 按实际用量应付 | 205,500 | ¥3.000300 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798600016,
  "created_at": 1798600016,
  "data": [
    {
      "preview_image_url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/%2F3drapid/output/1403774628/preview_4c4febaf-3d7b-4c54-8c41-413012c29683_0.png",
      "type": "glb",
      "url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3drapid/output/1403774628/4c4febaf-3d7b-4c54-8c41-413012c29683_0.glb"
    }
  ],
  "object": "3d_job",
  "request_id": "53a410df-b504-47c5-ae15-117d7c90f527",
  "result_credit_consumed": 25,
  "result_credit_details": "{\"base\":15,\"pbr\":10}",
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_eoO1IhHl9WBWtOEMLM2Qtd2zIodGOJxW",
  "object": "3d.generation",
  "model": "hy-3d-express",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3drapid/output/1403774628/4c4febaf-3d7b-4c54-8c41-413012c29683_0.glb",
      "format": "glb",
      "preview_url": "https://hunyuan-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/%2F3drapid/output/1403774628/preview_4c4febaf-3d7b-4c54-8c41-413012c29683_0.png"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 25
  },
  "amount": "3.000300",
  "created_at": 1798600016,
  "submit_time": 1798599925,
  "finish_time": 1798600016
}
```

### 消费日志
```json
[
  {
    "id": 4276,
    "user_id": 1,
    "created_at": 1798599925,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 25.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "hy-3d-express",
    "quota": 205500,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "20261230030525861720008268d9d6wNf78grl",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
