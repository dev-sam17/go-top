package ui

import (
	"fmt"

	"github.com/mum4k/termdash/container"
	"github.com/mum4k/termdash/linestyle"
	"github.com/mum4k/termdash/terminal/terminalapi"

	"github.com/themaverickhome/go-top/internal/theme"
)

// BuildLayout constructs the full termdash container layout.
//
// Layout:
// ┌──────────────────┬──────────────────┐
// │    CPU Panel     │  Memory Panel    │  ← Top (50%)
// ├──────────────────┼──────────────────┤
// │    GPU Panel     │  Network Panel   │  ← Middle (50%)
// ├──────────────────┴──────────────────┤
// │              Footer                 │  ← Bottom (7%)
// └─────────────────────────────────────┘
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
										// Info text with core details
										container.PlaceWidget(cpuPanel.InfoText),
									),
									container.SplitPercent(40),
								),
							),
							container.Right(
								// Memory Panel
								container.Border(linestyle.Light),
								container.BorderTitle(" Memory "),
								container.BorderTitleAlignLeft(),
								container.BorderColor(theme.DarkGray),
								container.TitleColor(theme.Magenta),
								container.SplitHorizontal(
									container.Top(
										// Memory gauge bars
										container.SplitHorizontal(
											container.Top(
												container.SplitHorizontal(
													container.Top(
														container.SplitHorizontal(
															container.Top(
																container.SplitHorizontal(
																	container.Top(
																		container.Border(linestyle.None),
																		container.PlaceWidget(memPanel.TotalBar),
																	),
																	container.Bottom(
																		container.Border(linestyle.None),
																		container.PlaceWidget(memPanel.UsedBar),
																	),
																	container.SplitPercent(50),
																),
															),
															container.Bottom(
																container.Border(linestyle.None),
																container.PlaceWidget(memPanel.BufferedBar),
															),
															container.SplitPercent(67),
														),
													),
													container.Bottom(
														container.Border(linestyle.None),
														container.PlaceWidget(memPanel.FreeBar),
													),
													container.SplitPercent(75),
												),
											),
											container.Bottom(
												container.Border(linestyle.None),
												container.PlaceWidget(memPanel.CachedBar),
											),
											container.SplitPercent(80),
										),
									),
									container.Bottom(
										// Memory info text + Swap bar
										container.SplitHorizontal(
											container.Top(
												container.PlaceWidget(memPanel.InfoText),
											),
											container.Bottom(
												container.Border(linestyle.None),
												container.PlaceWidget(memPanel.SwapBar),
											),
											container.SplitPercent(80),
										),
									),
									container.SplitPercent(50),
								),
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
										// GPU info text
										container.SplitHorizontal(
											container.Top(
												container.PlaceWidget(gpuPanel.InfoText),
											),
											container.Bottom(
												container.Border(linestyle.None),
												container.PlaceWidget(gpuPanel.VRAMBar),
											),
											container.SplitPercent(85),
										),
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
