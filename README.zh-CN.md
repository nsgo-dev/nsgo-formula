# NSGo Formula

[English](README.md) | 简体中文

为 [NSGo](https://github.com/nsgo-dev/nsgo) 应用原生排版数学公式。[Untie](https://github.com/caelyreth/untie) 排版 TeX 和 Typst 公式，本模块用 New Computer Modern Math 字体把它们画在画布上：行内公式落在所在文本的基线上，行间公式单独成行。公式跟随文本的字号和颜色；行间公式过宽时在关系符和运算符处换行；辅助技术会用英文或中文读出公式的内容；复制时得到 TeX 和 Presentation MathML。

## 安装

```sh
go get github.com/nsgo-dev/nsgo-formula
```

模块内嵌 1.4 MB 的数学字体；应用只有导入本模块时才会链接它、Untie 和字体。

## 在 TextView 中排版公式

把插件交给文本视图，其中的 `$…$`、`$$…$$`、`\(…\)` 和 `\[…\]` 公式就会被排版：

```go
import (
	"github.com/nsgo-dev/nsgo/base/textview"

	formula "github.com/nsgo-dev/nsgo-formula"
)

textview.TextView{Markdown: source, Plugins: []textview.Plugin{formula.Plugin()}}
```

`ui.TextView` 也有同样的 `Plugins` 字段，`textview.Provide` 可以把插件提供给某个作用域下的所有文本视图。`formula.Plugin()` 使用默认渲染器；`formula.NewRenderer(formula.Fonts{…})` 用你自己的数学字体、文本字体和后备字体创建渲染器，它的 `Plugin()` 方法用这些字体排版。

在其他地方用 `formula.View` 显示公式：`Source` 是 `Dialect`（`formula.TeX` 或 `formula.Typst`）写的公式，`Display` 表示单独成行的行间公式。

## 流式输出

回复流式输出时，公式的源码常常还不完整。给视图设置 `StreamingFunc`，它们会显示目前能解析的部分，而不把尚未到达的部分标成错误；函数返回 false 后，剩下的错误才显示出来，视图不会重建：

```go
streamingMath := textview.Plugin{RenderMath: func(cx *core.Scope, m textview.Math) core.Node {
	return formula.View{Source: m.TeX, Display: m.Display, StreamingFunc: streaming.Get}
}}

ui.TextView{MarkdownFunc: reply.Get, Options: textview.Options{Streaming: true}, Plugins: []textview.Plugin{streamingMath}}
```

## 复制为 MathML 和 TeX

在可选择的文本视图里选中并复制一个公式，剪贴板会得到纯文本（用 `$` 或 `$$` 包住的 TeX）、Presentation MathML（`application/mathml+xml`）和源码（`text/x-tex`）。用 `formula.Copy(cx, source, dialect, display)` 可以自己复制公式，Typst 公式写入 `text/x-typst`；`formula.MathML` 和 `formula.ClipboardItem` 不经过剪贴板，直接给出同样的内容。平台只能写纯文本时，复制得到源码。

## TSX

在 Go 宿主中以副作用方式导入 `tsx` 包，与 NSGo 的 `tsx/textview` 或 `tsx/ui` 并列。它把 `Formula` 注册到 TSX 模块 `nsgo-formula`，`go tool nsgo check` 会把类型写入 `.nsgo/types/nsgo-formula.d.ts`。

```go
import _ "github.com/nsgo-dev/nsgo-formula/tsx"
```

```tsx
import { TextView } from "nsgo/base";
import { Formula } from "nsgo-formula";

<TextView markdown={source}
  plugins={[{ renderMath: (math) => <Formula source={math.tex} display={math.display} /> }]} />
```

`Formula` 接受 `source`、`dialect`（`"tex"` 或 `"typst"`，类型为 `FormulaDialect`）、`display`、`streaming`、`accessibilityLabel` 和常用的样式属性，使用默认渲染器。沙箱中的代码包只有在其 `tsx.Sandbox` 的 `Modules` 列出 `"nsgo-formula"` 时才能导入它。

## 平台

| 平台 | 公式在哪里排版 | CI 检查 |
| --- | --- | --- |
| macOS、Windows、Linux | 在应用中，字体在主线程之外解析 | 在 macOS 上运行无头测试和原生测试 |
| iOS、iPadOS、Android | 在应用中，与桌面相同 | vet 检查 |
| watchOS | 在应用中，经 SwiftUI 和 Core Graphics 的画布宿主绘制 | vet 检查 |
| Web | 在专用的 Web Worker `nsgo-worker.js` 中，由 nsgo 工具写在应用旁边；浏览器没有 `Worker` 时在页面中 | 在 Chrome 中测试 |
| 鸿蒙、微信小程序 | 在应用自己的 WebAssembly 实例中 | vet 检查 |

在 Web 上，Worker 复用页面已编译的模块，不会重新下载或编译；页面从其他源加载应用时，改从 `Blob` 启动 Worker。字体加载完成前，公式显示为一个空的 em 方块。

## 示例

[`examples/formulas`](examples/formulas) 展示一份含行内和行间公式的文档、一个复制为 MathML 的 Typst 公式，以及一条流式输出公式的聊天回复：

```sh
go tool nsgo dev examples/formulas
```

## 开发

```sh
go tool nsgo check
go tool nsgo test
go tool nsgo test -target macos
go tool nsgo test -target web
```

## 许可

Apache License 2.0；见 [LICENSE](LICENSE) 和 [NOTICE](NOTICE)，后者注明了 Untie（MIT 或 Apache 2.0）及其 MyGo 适配，以及采用 GUST Font License 的 New Computer Modern Math（[fonts/LICENSE](fonts/LICENSE)）。
