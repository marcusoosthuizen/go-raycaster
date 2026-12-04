package main

import (
	"math"
	"runtime"
	"time"

	"github.com/go-gl/gl/v2.1/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

type Window struct {
	width  int
	height int
}

type Map struct {
	width  int
	height int
	grid   [][]int
}

type Player struct {
	x, y, dx, dy, px, py float64 // d = direction, p = plane
}

func init() {
	// This is needed to arrange that main() runs on main thread.
	// See documentation for functions that are only allowed to be called from the main thread.
	runtime.LockOSThread()
}

func main() {
	err := glfw.Init()
	if err != nil {
		panic(err)
	}
	defer glfw.Terminate()

	level := Map{width: 24, height: 24, grid: [][]int{}}
	level.grid = [][]int{
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 2, 2, 2, 2, 2, 0, 0, 0, 0, 3, 0, 3, 0, 3, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0, 0, 3, 0, 0, 0, 3, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 2, 2, 0, 2, 2, 0, 0, 0, 0, 3, 0, 3, 0, 3, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 4, 4, 4, 4, 4, 4, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 0, 4, 0, 0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 0, 0, 0, 0, 5, 0, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 0, 4, 0, 0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 0, 4, 4, 4, 4, 4, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 4, 4, 4, 4, 4, 4, 4, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	}

	pl := Player{x: 22, y: 12, dx: -1, dy: 0, px: 0, py: 0.66}

	screen := Window{width: 640, height: 480}
	window, err := glfw.CreateWindow(screen.width, screen.height, "raycaster", nil, nil)
	if err != nil {
		panic(err)
	}
	window.MakeContextCurrent()

	if err := gl.Init(); err != nil {
		panic(err)
	}

	gl.Viewport(0, 0, int32(screen.width), int32(screen.height))

	gl.MatrixMode(gl.PROJECTION)
	gl.LoadIdentity()
	gl.Ortho(
		0, float64(screen.width), // left, right
		0, float64(screen.height), // bottom, top
		-1, 1, // near, far
	)

	gl.MatrixMode(gl.MODELVIEW)
	gl.LoadIdentity()

	gl.ClearColor(0, 0, 0, 1)

	now := time.Now()
	var last time.Time
	var frameTime, moveSpeed, rotSpeed float64
	for !window.ShouldClose() {
		gl.Clear(gl.COLOR_BUFFER_BIT)
		for x := 0; x < screen.width; x++ {
			var cameraX float64 = 2*float64(x)/float64(screen.width) - 1
			var rayDirX float64 = pl.dx + pl.px*cameraX
			var rayDirY float64 = pl.dy + pl.py*cameraX

			mapX := int(pl.x)
			mapY := int(pl.y)

			var sideDistX, sideDistY, deltaDistX, deltaDistY, perpWallDist float64
			if rayDirX == 0 {
				deltaDistX = 1e30
			} else {
				deltaDistX = math.Abs(1 / rayDirX)
			}
			if rayDirY == 0 {
				deltaDistY = 1e30
			} else {
				deltaDistY = math.Abs(1 / rayDirY)
			}

			var stepX, stepY, side int
			hit := 0

			if rayDirX < 0 {
				stepX = -1
				sideDistX = (pl.x - float64(mapX)) * deltaDistX
			} else {
				stepX = 1
				sideDistX = (float64(mapX) + 1.0 - pl.x) * deltaDistX
			}
			if rayDirY < 0 {
				stepY = -1
				sideDistY = (pl.y - float64(mapY)) * deltaDistY
			} else {
				stepY = 1
				sideDistY = (float64(mapY) + 1.0 - pl.y) * deltaDistY
			}

			for hit == 0 {
				if sideDistX < sideDistY {
					sideDistX += deltaDistX
					mapX += stepX
					side = 0
				} else {
					sideDistY += deltaDistY
					mapY += stepY
					side = 1
				}
				if level.grid[mapX][mapY] > 0 {
					hit = 1
				}
			}

			if side == 0 {
				perpWallDist = sideDistX - deltaDistX
			} else {
				perpWallDist = sideDistY - deltaDistY
			}

			lineHeight := int(float64(screen.height) / perpWallDist)
			var drawStart int = -lineHeight/2 + screen.height/2
			if drawStart < 0 {
				drawStart = 0
			}
			var drawEnd int = lineHeight/2 + screen.height/2
			if drawEnd >= screen.height {
				drawEnd = screen.height - 1
			}

			gl.LoadIdentity()

			switch level.grid[mapX][mapY] {
			case 1:
				gl.Color3f(1, 0, 0)
			case 2:
				gl.Color3f(0, 1, 0)
			case 3:
				gl.Color3f(0, 0, 1)
			case 4:
				gl.Color3f(1, 1, 1)
			default:
				gl.Color3f(1, 1, 0)
			}

			if side == 1 {
				switch level.grid[mapX][mapY] {
				case 1:
					gl.Color3f(0.5, 0, 0)
				case 2:
					gl.Color3f(0, 0.5, 0)
				case 3:
					gl.Color3f(0, 0, 0.5)
				case 4:
					gl.Color3f(0.5, 0.5, 0.5)
				default:
					gl.Color3f(0.5, 0.5, 0)
				}
			}

			gl.Begin(gl.LINES)
			gl.Vertex2f(float32(x), float32(drawStart))
			gl.Vertex2f(float32(x), float32(drawEnd))
			gl.End()
		}

		window.SwapBuffers()
		glfw.PollEvents()

		last = now
		now = time.Now()
		frameTime = now.Sub(last).Seconds()
		println(1.0 / frameTime)

		moveSpeed = frameTime * 5.0
		rotSpeed = frameTime * 2.5

		if window.GetKey(glfw.KeyW) == glfw.Press {
			if level.grid[int(pl.x+pl.dx*moveSpeed)][int(pl.y)] == 0 {
				pl.x += pl.dx * moveSpeed
			}
			if level.grid[int(pl.x)][int(pl.y+pl.dy*moveSpeed)] == 0 {
				pl.y += pl.dy * moveSpeed
			}
		}
		if window.GetKey(glfw.KeyS) == glfw.Press {
			if level.grid[int(pl.x-pl.dx*moveSpeed)][int(pl.y)] == 0 {
				pl.x -= pl.dx * moveSpeed
			}
			if level.grid[int(pl.x)][int(pl.y-pl.dy*moveSpeed)] == 0 {
				pl.y -= pl.dy * moveSpeed
			}
		}
		if window.GetKey(glfw.KeyA) == glfw.Press {
			if level.grid[int(pl.x-pl.dy*moveSpeed)][int(pl.y)] == 0 {
				pl.x -= pl.dy * moveSpeed
			}
			if level.grid[int(pl.x)][int(pl.y+pl.dx*moveSpeed)] == 0 {
				pl.y += pl.dx * moveSpeed
			}
		}
		if window.GetKey(glfw.KeyD) == glfw.Press {
			if level.grid[int(pl.x+pl.dy*moveSpeed)][int(pl.y)] == 0 {
				pl.x += pl.dy * moveSpeed
			}
			if level.grid[int(pl.x)][int(pl.y-pl.dx*moveSpeed)] == 0 {
				pl.y -= pl.dx * moveSpeed
			}
		}
		if window.GetKey(glfw.KeyLeft) == glfw.Press {
			oldDirX := pl.dx
			pl.dx = pl.dx*math.Cos(rotSpeed) - pl.dy*math.Sin(rotSpeed)
			pl.dy = oldDirX*math.Sin(rotSpeed) + pl.dy*math.Cos(rotSpeed)
			oldPlaneX := pl.px
			pl.px = pl.px*math.Cos(rotSpeed) - pl.py*math.Sin(rotSpeed)
			pl.py = oldPlaneX*math.Sin(rotSpeed) + pl.py*math.Cos(rotSpeed)
		}
		if window.GetKey(glfw.KeyRight) == glfw.Press {
			oldDirX := pl.dx
			pl.dx = pl.dx*math.Cos(-rotSpeed) - pl.dy*math.Sin(-rotSpeed)
			pl.dy = oldDirX*math.Sin(-rotSpeed) + pl.dy*math.Cos(-rotSpeed)
			oldPlaneX := pl.px
			pl.px = pl.px*math.Cos(-rotSpeed) - pl.py*math.Sin(-rotSpeed)
			pl.py = oldPlaneX*math.Sin(-rotSpeed) + pl.py*math.Cos(-rotSpeed)
		}
	}
}

// credit: https://lodev.org/cgtutor/raycasting.html
