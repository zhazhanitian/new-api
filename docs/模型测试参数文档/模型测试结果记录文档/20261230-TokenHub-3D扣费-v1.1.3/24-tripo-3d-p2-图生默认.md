# 24. tripo-3d-p2 图生默认

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 11:56:32  |  模型：`tripo-3d-p2`  |  档位：图生带纹理，预估 110 积分

### 调用参数
```json
{
  "model": "tripo-3d-p2",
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
| 预估积分 | 110 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **527,340** |
| 预期预扣 USD | $1.0547 |
| 预期预扣 RMB | ¥7.699164 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 0.91s |
| task_id | `task_y3xtWE3C7RRiJ3wVkQktoaZDPBSFEjAC` |
| request_id | 202612300356327331210008268d9d6mDoRgA83 |

```json
{
  "model": "tripo-3d-p2",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_y3xtWE3C7RRiJ3wVkQktoaZDPBSFEjAC"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 527,340 | 7.699164 |
| 消费日志 Quota | 527,340 | 7.699164 |
| **预扣金额** | **527,340** | **¥7.699164** |
| 预期扣减 | 527,340 | ¥7.699164 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 9 |
| 完成耗时 | 64.1s |
| progress | 100% |
| 输出文件数 | 1 |
| 查询 credits | 110 |
| 上游实际积分 | 110 |

**模型文件**: glb: https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/061c4607-4d7b-48a5-bc40-d6ba8687c007.glb

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 527,340 | ¥7.699164 |
| 平台记录最终消费 | 527,395 | **¥7.699967** |
| 按实际用量应付 | 527,395 | ¥7.699967 |
| 差额 | — | +¥0.000803（补扣） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "completed_at": 1798603053,
  "created_at": 1798603053,
  "credits_consumed": 110,
  "id": "453bfc1c-2697-4254-ad7d-9a29c320b564",
  "input": {
    "model_version": "P2-20260801",
    "resource_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/tripo/input/1403774628/061c4607-4d7b-48a5-bc40-d6ba8687c007_input_1798602993471750622.jpeg"
  },
  "output": {
    "model_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/061c4607-4d7b-48a5-bc40-d6ba8687c007.glb",
    "rendered_image_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/061c4607-4d7b-48a5-bc40-d6ba8687c007_rendered.webp",
    "type": "image_to_model"
  },
  "result_credit_consumed": 0,
  "status": "success"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_y3xtWE3C7RRiJ3wVkQktoaZDPBSFEjAC",
  "object": "3d.generation",
  "model": "tripo-3d-p2",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/061c4607-4d7b-48a5-bc40-d6ba8687c007.glb",
      "format": "glb",
      "preview_url": "https://vcg-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/3dtripo/output/1403774628/061c4607-4d7b-48a5-bc40-d6ba8687c007_rendered.webp"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 110
  },
  "amount": "7.699967",
  "created_at": 1798603053,
  "submit_time": 1798602993,
  "finish_time": 1798603053
}
```

### 消费日志
```json
[
  {
    "id": 4302,
    "user_id": 1,
    "created_at": 1798602993,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 110.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-p2",
    "quota": 527340,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300356327331210008268d9d6mDoRgA83",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.009589,\"request_path\":\"/v1/3d/generations\"}"
  },
  {
    "id": 4303,
    "user_id": 1,
    "created_at": 1798603053,
    "type": 2,
    "content": "adaptor计费调整",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "tripo-3d-p2",
    "quota": 55,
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
    "other": "{\"actual_quota\":527395,\"credits\":110,\"group_ratio\":1,\"model_price\":0.009589,\"pre_consumed_quota\":527340,\"task_id\":\"task_y3xtWE3C7RRiJ3wVkQktoaZDPBSFEjAC\"}"
  }
]
```
