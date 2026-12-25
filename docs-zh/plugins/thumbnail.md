# 缩略图

thumbnail 插件把文件的内容做成一张小图：照片、PDF 或演示文稿的第一页、视频中的一帧。图由 Quick Look 生成，与它为访达生成的相同，因此用户安装的应用所支持的文件它也认识。它完全用 Go 实现：没有 JavaScript 包，也不需要 `mygo.Use`。它在 macOS 上可用；在其他系统上，`Make` 返回 `errors.ErrUnsupported`。

```go
import "github.com/egoist/mygo/plugins/thumbnail"

go func() {
	img, err := thumbnail.Make(ctx, thumbnail.Request{
		Path: path, Width: 320, Height: 320, Scale: 2, // DIPs, and pixels a DIP
	})
	if err != nil {
		return // keep the file's icon and name
	}
	c.Post(func() { shown.Set(ui.NewBitmap(img)) })
}()
```

`Make` 会等待系统完成：请在 goroutine 中调用，不要在主线程上调用。图片保持文件内容的形状，不超过所要求的尺寸，也不会放大。结束 context 会让系统停止生成。

## 内容的图片，或者没有

对于系统无法显示的文件，例如归档或损坏的图片，`Make` 返回 `thumbnail.ErrNone`。它绝不会用文件的图标代替，因此得到的图片总是文件里的内容。

图片反映文件当前的样子，这里不做任何缓存：要显示很多图片的应用，可以按路径、大小和最后修改时间保留自己需要的那些。

## 为它预留位置

`Measure` 只读取文件开头，返回文件内容的尺寸，速度足够快，可以在创建视图时调用：

```go
w, h, ok := thumbnail.Measure(path) // pixels, or the points of a page
```

它认识图片（按显示时的方向）和 PDF。视频或演示文稿的形状，就是 `Make` 返回的图片的形状。
