# 通用主题扩展框架

主题扩展在 `feat/theme-framework` 分支实现。main 及原有稳定 EXE 不随分支修改。

## 职责和目录

| 位置 | 职责 |
| --- | --- |
| `ui/themes/definition.go` | 主题元数据、明暗变体、语义颜色、区域、字体、图标、纹理和样式能力契约 |
| `ui/themes/registry.go` | 注册与发现、校验、默认值继承、资源按需读取、共享不可变资源与准备结果 |
| `ui/theme_definition_default.go` | 默认主题定义及标准语义颜色映射 |
| `ui/theme_definition_cyberpunk.go` | Cyberpunk 的配色、资源映射、区域强调色与装饰能力 |
| `ui/theme_manager.go` | 准备目标主题、应用、成功后保存选择、失败恢复 |
| `ui/theme.go` | 将定义适配为 Fyne 的 Color、Font、Icon、Size 接口 |
| `ui/theme_tokens.go`、`ui/navigation_theme.go` | 区域和导航样式适配，不判断主题名称 |
| `ui/theme_icons.go` | 图标角色句柄；已存在的按钮按当前主题解析图标 |
| `ui/theme_frame.go`、`ui/terminal_log.go` | 按统一样式能力绘制装饰和日志，不绑定 Cyberpunk |
| `assets/themes/<主题目录>/` | 主题自己的资源；`assets/themes/embed.go` 使用 `*/*` 自动打包 |

设置页从注册表生成选项。内置主题的 ID、资源路径与特殊配色集中在各自定义文件中，控件不再调用 `cyberpunkActive()`。

## 添加一个主题

当前支持随程序编译的 Go 主题定义，不是外部 DLL 插件或运行时 JSON 热加载。
通常只需新增 `ui/theme_definition_ocean.go`；需要专用资源时再增加 `assets/themes/ocean/`。

```go
package ui

import (
    "image/color"
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/theme"
    "server-installer/ui/themes"
)

func init() {
    accent := color.NRGBA{R: 24, G: 130, B: 170, A: 255}
    mustRegisterTheme(themes.Definition{
        ID: "ocean", Name: "Ocean", PreviewText: "Ocean 主题预览",
        Light: themes.Variant{Colors: map[fyne.ThemeColorName]color.Color{
            theme.ColorNamePrimary: accent,
        }},
        Dark: themes.Variant{Colors: map[fyne.ThemeColorName]color.Color{
            theme.ColorNamePrimary: accent,
        }},
    })
}
```

未声明的颜色、尺寸、图标继承默认主题；未声明的字体使用现有中文常规、粗体、等宽字体。`DarkOnly` 可限制为暗色，不改变用户对默认主题保存的明暗偏好。

专用资源通过惰性 Source 声明，例如：

```go
import themeassets "server-installer/assets/themes"

// 添加到 Definition.Fonts；文件应为 Fyne 支持的单字体 TTF/OTF。
Fonts: map[themes.FontRole]themes.Source{
    themes.Monospace: themes.File(themeassets.Resources,
        "ocean/Mono-Regular.ttf", "ocean-Mono-Regular.ttf"),
},
```

`Source.Key` 必须唯一标识不可变的文件内容。同一字体用于多个主题或字体角色时，应复用同一个 Key；不同内容不能共用 Key。注册时不会执行 Load。框架校验 SFNT 元数据，实际字体解析、字形处理与绘制继续使用现有 Fyne 实现；没有引入字体 Face 加载器。

Style 声明可复用的表现能力：PanelFrame、ButtonOutline、LogHeader、ColorizeStatus、ColorizeLogs、CompactProgress、TitleSize。装饰样式需要声明相应 CornerTop/CornerBottom 纹理。现有能力覆盖配色、字体、图标、纹理及当前两种主题的表现形式；未来全新的控件几何或交互仍需要扩展通用渲染能力。

## 生命周期和失败处理

1. 注册定义，不读取字体、图标和纹理文件。
2. 选择主题时准备其实际需要的资源，合并默认定义中的缺省项。
3. 全部资源有效后才提交共享资源缓存；失败时不保留半套资源。
4. 同一资源 Key 和同一主题的准备结果只创建一次，后续切换直接复用。
5. Fyne 在绘制或测量实际用到的字体时解析，保留 main 的字体模型共享和文本缓存清理机制。
6. 应用成功后才保存选择。文件缺失、空资源、无效字体或加载函数异常时保留当前主题；已保存主题失效时回退默认主题。同步应用异常时尝试恢复原主题，再尝试 Fyne 内置主题。

这次没有合入被冻结的完整卸载实验，也没有修改 Fyne 内部代码。已访问主题的资源字节和字体解析缓存会保留以便复用；不保证只保留当前主题，不宣称完整卸载或严格零停顿。增加未选择的主题不会预加载其字体，多个主题共享同一字体资源时不会按主题数量复制该字体。

原有页面、终端、弹窗和任务状态对象继续保留；切换不销毁 renderer 或重建业务页面。

## 验证

```powershell
go test ./...
go test -race ./ui/themes -count=1
```

测试覆盖第三主题自动出现在现有设置页、既有图标句柄切换、连续 48 次切换、弹窗输入保留、安装及 Check 任务不被中断、字体资源共享、12 个未选择主题不加载字体、丢失资源、损坏字体、加载异常和默认主题回退。

`TestBusinessRenderersDoNotBranchOnThemeIdentity` 检查具体主题判断是否再次进入通用 UI。新增主题无需修改此检查。
`TestThemeCapture` 可重现多个页面、终端、不同窗口宽度及弹窗截图；改造前截图保存在 `.build/theme-framework-baseline/`，方便逐像素比较。

### 本次验证记录

环境：Windows amd64、Go 1.26.5；界面截图和 Go 堆测量使用 Fyne 软件测试驱动。

| 检查 | 结果 |
| --- | --- |
| `go test ./...` | 通过，包含现有业务测试及新主题框架测试 |
| `go test -race ./ui/themes -count=1` | 通过 |
| 第三个测试主题通过原设置页切换 | 自动发现，图标、配色和暗色限制生效 |
| 默认、Cyberpunk、第三主题连续切换 48 次 | 通过，弹窗输入保留，通用中文字体资源句柄未重建 |
| 12 个额外定义的惰性资源检查 | 未选择时字体读取数为 0，共用字体 Key 只读取一次 |
| 现有设置下拉框 40 次切换 | GC 后 Go HeapAlloc 稳定在约 197.7～198.2 MiB，与 main 既有记录相同 |
| 原有页面及弹窗截图 33 张 | 31 张逐像素一致；两张文件选择框仅测试临时目录的随机数字不同 |
| Fyne 内部代码 | 无修改，沿用 main 的字体解析模型缓存 |

内存数字不是进程工作集或 GPU 显存。本次不重新执行被冻结的完整卸载实验，也不据此承诺完整资源释放或零停顿。任务连续性使用隔离的模拟安装与 Check 执行器验证，没有连接真实服务器。
