# 19. tripo-3d-3.1 图生默认

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:49:00  |  模型：`tripo-3d-3.1`  |  档位：图生带纹理，预估 30 积分

### 调用参数
```json
{
  "model": "tripo-3d-3.1",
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
| polygon_type | 未传 | 本用例计价相关参数 |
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
| 耗时 | 1.00s |
| task_id | `task_kvmm8oMJSz01OSR2AmRVxIIEW5ZquV2R` |
| request_id | 202612300349006546420008268d9d6PBexhozE |

```json
{
  "model": "tripo-3d-3.1",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_kvmm8oMJSz01OSR2AmRVxIIEW5ZquV2R"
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
| 轮询次数 | 19 |
| 完成耗时 | 144.2s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 30 |
| 上游实际积分 | 30 |

**模型文件**: glb: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/5d4dd06c-2f8a-4ae1-99dc-9d10473f075e.glb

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
  "completed_at": 1798602678,
  "created_at": 1798602678,
  "credits_consumed": 30,
  "id": "ebc4ec9c-1c37-4933-9df0-63052175aba6",
  "input": {
    "model_version": "v3.1-20260211",
    "resource_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/tripo/input/1403774628/5d4dd06c-2f8a-4ae1-99dc-9d10473f075e_input_1798602541590762328.jpeg"
  },
  "output": {
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/5d4dd06c-2f8a-4ae1-99dc-9d10473f075e.glb",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/5d4dd06c-2f8a-4ae1-99dc-9d10473f075e_rendered.webp",
    "type": "image_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_kvmm8oMJSz01OSR2AmRVxIIEW5ZquV2R",
  "object": "3d.generation",
  "model": "tripo-3d-3.1",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/5d4dd06c-2f8a-4ae1-99dc-9d10473f075e.glb",
      "format": "glb",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/5d4dd06c-2f8a-4ae1-99dc-9d10473f075e_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 30
  },
  "amount": "2.099991",
  "created_at": 1798602678,
  "submit_time": 1798602541,
  "finish_time": 1798602678
}
```

### 消费日志
```json
[
  {
    "id": 4292,
    "user_id": 1,
    "created_at": 1798602541,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 30.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.1",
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
    "request_id": "202612300349006546420008268d9d6PBexhozE",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4293,
    "user_id": 1,
    "created_at": 1798602678,
    "type": 2,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-3.1",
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
    "other": "{\"actual_quota\":143835,\"credits\":30,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":143820,\"task_id\":\"task_kvmm8oMJSz01OSR2AmRVxIIEW5ZquV2R\"}"
  }
]
```
