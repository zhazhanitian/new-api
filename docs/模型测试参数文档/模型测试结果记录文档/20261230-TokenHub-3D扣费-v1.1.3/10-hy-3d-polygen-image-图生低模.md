# 10. hy-3d-polygen-image 图生低模

> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。

> 执行时间：2026/12/30 10:34:57  |  模型：`hy-3d-polygen-image`  |  档位：固定 50 积分

### 调用参数
```json
{
  "model": "hy-3d-polygen-image",
  "metadata": {
    "images": [
      {
        "url": "https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg"
      }
    ],
    "face_count": 8000,
    "polygon_type": "triangle"
  }
}
```

### 价格变量核对
| 变量 | 请求值 | 说明 |
|---|---|---|
| images | 1 张 | 本用例计价相关参数 |
| face_count | 8000 | 本用例计价相关参数 |
| polygon_type | triangle | 本用例计价相关参数 |
| 预估积分 | 50 | 适配器 EstimateBilling |

### 预期扣费
| 项目 | 值 |
|---|---|
| 预期 HTTP 状态 | 200 |
| 预期预扣 Quota | **411,000** |
| 预期预扣 USD | $0.8220 |
| 预期预扣 RMB | ¥6.000600 |
| 结算方式 | 按预估积分预扣，成功后按查询返回的实际积分多退少补 |

### 提交结果
| 项目 | 值 |
|---|---|
| HTTP 状态 | 200（预期 200）✅ |
| 耗时 | 7.23s |
| task_id | `task_tU5gE6bzjUEWiK0olZ6tSsF6EwZXdQxo` |
| request_id | 202612300234571316890008268d9d6DLnqXwI5 |

```json
{
  "model": "hy-3d-polygen-image",
  "object": "3d.generation",
  "status": "QUEUED",
  "task_id": "task_tU5gE6bzjUEWiK0olZ6tSsF6EwZXdQxo"
}
```

### 扣费分析（提交时）
| 项目 | Quota | RMB |
|---|---|---|
| 任务首次查询 amount | 411,000 | 6.000600 |
| 消费日志 Quota | 411,000 | 6.000600 |
| **预扣金额** | **411,000** | **¥6.000600** |
| 预期扣减 | 411,000 | ¥6.000600 |
| 预扣是否符合 | ✅ 符合 | — |
| 分组倍率 | 1 | — |

### 任务轮询
| 项目 | 值 |
|---|---|
| 最终状态 | **SUCCESS** |
| 轮询次数 | 6 |
| 完成耗时 | 40.4s |
| progress | 100% |
| 输出文件数 | 3 |
| 查询 credits | 50 |
| 上游实际积分 | 50 |

**模型文件**: glb: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.glb  
obj: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.obj  
fbx: https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.fbx

#### 最终结算（多退少补）
| 项目 | Quota | RMB |
|---|---|---|
| 预扣金额 | 411,000 | ¥6.000600 |
| 平台记录最终消费 | 411,000 | **¥6.000600** |
| 按实际用量应付 | 411,000 | ¥6.000600 |
| 差额 | — | ¥0.000000（无差额） |
| 最终扣费是否符合 | ✅ 最终扣费符合预期 | — |

#### 原始上游响应
```json
{
  "created_at": 1798598152,
  "data": [
    {
      "fbx_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.fbx",
      "glb_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.glb",
      "image_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.png",
      "obj_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.obj",
      "quads_info": ""
    }
  ],
  "object": "3d_job",
  "request_id": "fd65f4f2-fee7-4e11-9027-805d0634f33a",
  "result_credit_consumed": 50,
  "status": "completed"
}
```

#### 网关查询响应
```json
{
  "task_id": "task_tU5gE6bzjUEWiK0olZ6tSsF6EwZXdQxo",
  "object": "3d.generation",
  "model": "hy-3d-polygen-image",
  "status": "SUCCESS",
  "progress": "100%",
  "files": [
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.glb",
      "format": "glb",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.png"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.obj",
      "format": "obj",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.png"
    },
    {
      "url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.fbx",
      "format": "fbx",
      "preview_url": "https://ai3d-prod-1258344699.cos.ap-guangzhou.tencentcos.cn/polygenimage/output/1403774628/0bced22a-5750-471d-a8e8-312c236a977f_output.png"
    }
  ],
  "usage": {
    "input_tokens": 0,
    "output_tokens": 0,
    "total_tokens": 0,
    "credits": 50
  },
  "amount": "6.000600",
  "created_at": 1798598152,
  "submit_time": 1798598104,
  "finish_time": 1798598151
}
```

### 消费日志
```json
[
  {
    "id": 4264,
    "user_id": 1,
    "created_at": 1798598104,
    "type": 2,
    "content": "操作 3dGenerate, 计算参数：credits: 50.00",
    "username": "admin",
    "token_name": "开发部署模型测试",
    "model_name": "hy-3d-polygen-image",
    "quota": 411000,
    "prompt_tokens": 0,
    "completion_tokens": 0,
    "use_time": 0,
    "is_stream": false,
    "channel_id": 25,
    "channel_name": null,
    "token_id": 1,
    "group": "default",
    "ip": "",
    "request_id": "202612300234571316890008268d9d6DLnqXwI5",
    "other": "{\"group_ratio\":1,\"is_task\":true,\"model_price\":0.01644,\"request_path\":\"/v1/3d/generations\"}"
  }
]
```
