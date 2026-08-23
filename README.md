# bem-rotor

bem-rotor 是水平轴风力机的叶素动量（BEM）核算工具。输入一份转子文档——径向叶素（半径、弦长、扭角）、翼型 Cl/Cd 表、叶片数、叶尖速比 λ 与来流参数——它对每个叶素迭代轴向/切向诱导因子（a、a′），叠加 Prandtl 叶尖损失 F 与 Glauert 经验修正，输出当地攻角、dT、dQ，并给出全风轮 Cp、Ct 与功率。能力边界：这是叶素级气动核算内核，Cp 不超过 Betz 极限 16/27，迭代不收敛时如实报错，不做场站发电量之类的外层应用。

## 用法

一条可复现的命令：

```text
go run . -solve example/three-blade.json
```

`example/three-blade.json` 是三叶片参考算例（R=10 m，λ=7），输出形如：

```text
Cp=0.47xx  Ct=0.81xx  (Betz limit 16/27=0.5926, ratio 0.80x)
thrust=... N  torque=... Nm  power=... W
converged after ... iterations, residual ...e-07
   r/R     r(m)   lambda_r     a      a'    alpha(deg)  tip_loss     dT(N)      dQ(Nm)      dCp
...
```

其他命令：

```text
bem-rotor -stations example/three-blade.json   打印各半径攻角、dT、dQ（JSON）
bem-rotor -csv example/three-blade.json        打印各叶素载荷（CSV，可接绘图工具）
bem-rotor -trace example/three-blade.json      打印收敛轨迹（每次迭代的最大残差）
bem-rotor -derive example/three-blade.json     打印派生几何（环带宽度、实度、λ_r、环面积）
bem-rotor -check example/three-blade.json      交叉规则自查（λ 抬升 Cp 上升、叶尖损失降梢载、单叶片 Cp 下降）
bem-rotor -http :8080                           启动 Web 控制台（可加载示例再算，画 Cp–λ 曲线）
bem-rotor -tol 1e-8 -maxiter 500 -solve <file>  覆盖迭代容差与上限
```

Web 模式：`go run . -http :8080` 后打开 http://localhost:8080，点「加载示例」填入算例，点「计算」即可。Cp–λ 折线的每个采样点都来自一次后端 `/api/bem` 计算，页面不写死曲线。

### 算例格式

```json
{
  "name": "three-blade",
  "blades": 3,
  "radius_m": 10,
  "tip_speed_ratio": 7,
  "inflow_mps": 10,
  "air_density": 1.225,
  "stations": [
    { "r": 2.0, "chord": 1.0, "twist_deg": 27.5 }
  ],
  "airfoil": {
    "name": "sample-polar",
    "alpha_deg": [-5, 0, 5, 8, 10, 15, 20],
    "cl": [-0.10, 0.45, 0.90, 1.05, 1.15, 1.30, 1.22],
    "cd": [0.012, 0.010, 0.012, 0.014, 0.016, 0.030, 0.055]
  }
}
```

- `stations`：至少 3 个，半径须严格递增且不超过 `radius_m`，均须为正。
- `airfoil`：攻角表须严格递增，Cl/Cd 按攻角线性插值，超出表范围线性外推。
- `inflow_mps`、`air_density` 可省略，缺省 10 m/s 与 1.225 kg/m³。

## 关键约定

- 诱导迭代采用经典动量更新，轴向诱导因子超过 0.4 时切换为 Glauert（Buhl）经验修正，防止 a 冲向 1。
- 叶尖损失用 Prandtl 公式 F=(2/π)·arccos(exp(−f))，使梢部载荷下降。
- 每个环带宽度用中心差分近似；Cp 用 0.5·ρ·V³·π·R² 归一化。
- 求解除独立「单站载荷」外全部在 `internal/`，`main.go` 只负责接线与子命令。

## 失败行为

λ≤0、叶片数为 0、半径≤0、半径无序、叶素少于 3、Cl 表为空或乱序等非法输入，CLI 向 stderr 输出错误并以非零退出；API 返回 400 与 `{"error":"…"}`。迭代达到上限未收敛时，CLI 打印部分结果后以非零退出，API 返回 422 与含残差的错误体——绝不静默输出错误数值。

## API

- `POST /api/bem`：算例 JSON → `a`、`a′`、`Cp`、`Ct`、各站 dT/dQ
- `POST /api/stations`：同上 → 各半径攻角、dT、dQ 明细
- `POST /api/check`：同一算例的交叉规则报告（含 λ 扫描点）
- `GET /api/example`：内置三叶片算例

## 构建与测试

```text
go build ./...
go test ./...
go run . -solve example/three-blade.json
```

## 目录

- `internal/spec/` — 算例模型、JSON 加载与校验、翼型极曲线插值
- `internal/bem/` — 诱导因子迭代、Prandtl 损失、Glauert 修正、载荷聚合与交叉规则
- `internal/webapi/` — `/api/*` 路由与错误体
- `example/` — 离线小算例
- `web/` — Go 同进程提供的 Web 控制台
