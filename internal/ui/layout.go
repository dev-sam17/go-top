package ui

import (
	"fmt"

	"github.com/mum4k/termdash/container"
	"github.com/mum4k/termdash/linestyle"
	"github.com/mum4k/termdash/terminal/terminalapi"

	"github.com/themaverickhome/go-top/internal/theme"
)

// BuildLayout constructs the full termdash container layout.
func BuildLayout(
	t terminalapi.Terminal,
	cpuPanel *CPUPanel,
	memPanel *MemoryPanel,
	gpuPanel *GPUPanel,
	netPanel *NetworkPanel,
	footer *Footer,
	cpuTitle string,
	gpuTitle string,
) (*container.Container, error) {

	c, err := container.New(
		t,
		container.Border(linestyle.Light),
		container.BorderColor(theme.DarkGray),
		container.SplitHorizontal(
			container.Top(
				container.SplitHorizontal(
					container.Top(
						// Top row: CPU | Memory
						container.SplitVertical(
							container.Left(
								// CPU Panel
								container.Border(linestyle.Light),
								container.BorderTitle(fmt.Sprintf(" CPU  %s ", cpuTitle)),
								container.BorderTitleAlignLeft(),
								container.BorderColor(theme.DarkGray),
								container.FocusedColor(theme.Cyan),
								container.TitleColor(theme.Cyan),
								container.SplitVertical(
									container.Left(
										// Donut
										container.PlaceWidget(cpuPanel.Donut),
									),
									container.Right(
										// Info text with core details and bars
										container.PlaceWidget(cpuPanel.InfoText),
									),
									container.SplitPercent(35),
								),
							),
							container.Right(
								// Memory Panel
								container.Border(linestyle.Light),
								container.BorderTitle(" Memory "),
								container.BorderTitleAlignLeft(),
								container.BorderColor(theme.DarkGray),
								container.TitleColor(theme.Magenta),
								container.PlaceWidget(memPanel.InfoText),
							),
							container.SplitPercent(50),
						),
					),
					container.Bottom(
						// Bottom row: GPU | Network
						container.SplitVertical(
							container.Left(
								// GPU Panel
								container.Border(linestyle.Light),
								container.BorderTitle(fmt.Sprintf(" GPU  %s ", gpuTitle)),
								container.BorderTitleAlignLeft(),
								container.BorderColor(theme.DarkGray),
								container.TitleColor(theme.Purple),
								container.SplitVertical(
									container.Left(
										// GPU info text and VRAM bar
										container.PlaceWidget(gpuPanel.InfoText),
									),
									container.Right(
										// GPU line chart
										container.PlaceWidget(gpuPanel.Chart),
									),
									container.SplitPercent(30),
								),
							),
							container.Right(
								// Network Panel
								container.Border(linestyle.Light),
								container.BorderTitle(" Network "),
								container.BorderTitleAlignLeft(),
								container.BorderColor(theme.DarkGray),
								container.TitleColor(theme.Cyan),
								container.SplitVertical(
									container.Left(
										// Network info text
										container.PlaceWidget(netPanel.InfoText),
									),
									container.Right(
										// Sparklines
										container.SplitHorizontal(
											container.Top(
												container.PlaceWidget(netPanel.DownSparkline),
											),
											container.Bottom(
												container.PlaceWidget(netPanel.UpSparkline),
											),
											container.SplitPercent(50),
										),
									),
									container.SplitPercent(40),
								),
							),
							container.SplitPercent(50),
						),
					),
					container.SplitPercent(50),
				),
			),
			container.Bottom(
				// Footer
				container.Border(linestyle.Light),
				container.BorderColor(theme.DarkGray),
				container.TitleColor(theme.Cyan),
				container.PlaceWidget(footer.Text),
			),
			container.SplitPercent(93),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("building layout: %w", err)
	}

	return c, nil
}
