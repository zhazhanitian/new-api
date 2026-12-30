# 14. miora-3d-1.2 图生默认

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:07:03  |  模型：`miora-3d-1.2`  |  档位：固定预估 25 积分

### 调用参数
```json
{
  "model": "miora-3d-1.2",
  "metadata": {
    "images": [
      {
        "url": "https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg"
      }
    ]
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| prompt | 未传 | 本用例计价相关参数 |
| images | 1 张 | 本用例计价相关参数 |
| geometry_only | 未传 | 本用例计价相关参数 |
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
| 耗时 | 0.89s |
| task_id | `task_rr1GaJJS6t9zKpAXcnz9DDzkzOglRtVN` |
| request_id | 202612300307033461630008268d9d6wvH3o7VT |

```json
{
  "model": "miora-3d-1.2",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_rr1GaJJS6t9zKpAXcnz9DDzkzOglRtVN"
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
| 轮询次数 | 23 |
| 完成耗时 | 176.2s |
| progress | 100% |
| 输出文件数 | 4 |
| 查询 credits | 20 |
| 上游实际积分 | 20 |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.glb  
obj: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.zip  
mtl: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.mtl  
texture_image: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181_texture.png

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 205,500 | ¥3.000300 |
| 平台记录最终消费 | 164,400 | **¥2.400240** |
| 按实际用量应付 | 164,400 | ¥2.400240 |
| 差额 | — | -¥0.600060（退还） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798600196,
  "data": [
    {
      "preview_image_url": "",
      "type": "glb",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.glb"
    },
    {
      "preview_image_url": "",
      "type": "obj",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.zip"
    },
    {
      "preview_image_url": "",
      "type": "mtl",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.mtl"
    },
    {
      "preview_image_url": "",
      "type": "texture_image",
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181_texture.png"
    }
  ],
  "object": "3d_job",
  "request_id": "30608f23-5860-4aa8-9937-658308832e94",
  "result_credit_consumed": 20,
  "result_credit_details": "{\"generate_type_normal\":20}",
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_rr1GaJJS6t9zKpAXcnz9DDzkzOglRtVN",
  "object": "3d.generation",
  "model": "miora-3d-1.2",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.glb",
      "format": "glb"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.zip",
      "format": "obj"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181.mtl",
      "format": "mtl"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/miora3d/output/1403774628/cd54bb6b-1559-44b2-b7bd-f7768eab89c1_1798600181_texture.png",
      "format": "texture_image"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 20
  },
  "amount": "2.400240",
  "created_at": 1798600196,
  "submit_time": 1798600024,
  "finish_time": 1798600196
}
```

### 消费日志
```json
[
  {
    "id": 4277,
    "user_id": 1,
    "created_at": 1798600024,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 25.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "miora-3d-1.2",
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
    "request_id": "202612300307033461630008268d9d6wvH3o7VT",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4278,
    "user_id": 1,
    "created_at": 1798600196,
    "type": 6,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "miora-3d-1.2",
    "quota": 41100,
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
    "other": "{\"actual_quota\":164400,\"credits\":25,\"group_ratio\":1,\"model_price\":0.01644,\"pre_consumed_quota\":205500,\"task_id\":\"task_rr1GaJJS6t9zKpAXcnz9DDzkzOglRtVN\"}"
  }
]
```
