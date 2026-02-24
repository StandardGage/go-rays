let canvas, ctx;
let tilesCompleted = 0;
let totalTiles = 0;
let rendering = false;
let paused = false;

document.addEventListener("DOMContentLoaded", () => {
    canvas = document.getElementById("render-canvas");
    ctx = canvas.getContext("2d");

    document.getElementById("render-btn").addEventListener("click", toggleRender);
    document.getElementById("pause-btn").addEventListener("click", togglePause);
    document.getElementById("denoise-btn").addEventListener("click", applyDenoise);

    window.runtime.EventsOn("tile:complete", onTileComplete);
    window.runtime.EventsOn("render:complete", onRenderComplete);
    window.runtime.EventsOn("render:error", onRenderError);
});

async function toggleRender() {
    if (rendering) {
        const btn = document.getElementById("render-btn");
        btn.disabled = true;
        btn.textContent = "Stopping...";
        await window.go.main.App.StopRender();
    } else {
        startRender();
    }
}

async function togglePause() {
    const btn = document.getElementById("pause-btn");
    if (paused) {
        await window.go.main.App.ResumeRender();
        paused = false;
        btn.textContent = "Pause";
    } else {
        await window.go.main.App.PauseRender();
        paused = true;
        btn.textContent = "Resume";
    }
}

async function startRender() {
    const config = {
        width: parseInt(document.getElementById("width-input").value) || 400,
        height: parseInt(document.getElementById("height-input").value) || 400,
        samplesPerPixel: parseInt(document.getElementById("spp-input").value) || 100,
        maxDepth: parseInt(document.getElementById("depth-input").value) || 30,
        scene: document.getElementById("scene-select").value,
        tileSize: parseInt(document.getElementById("tile-input").value) || 16,
    };

    canvas.width = config.width;
    canvas.height = config.height;
    ctx.fillStyle = "#000";
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    const btn = document.getElementById("render-btn");
    btn.textContent = "Stop Render";
    rendering = true;
    paused = false;

    const pauseBtn = document.getElementById("pause-btn");
    pauseBtn.textContent = "Pause";
    pauseBtn.style.display = "inline-block";

    tilesCompleted = 0;
    updateProgress(0, 0);
    document.getElementById("denoise-controls").style.display = "none";

    const info = await window.go.main.App.StartRender(config);
    totalTiles = info.totalTiles;
    updateProgress(0, totalTiles);
}

function onTileComplete(evt) {
    const binaryString = atob(evt.rgba);
    const len = binaryString.length;
    const bytes = new Uint8ClampedArray(len);
    for (let i = 0; i < len; i++) {
        bytes[i] = binaryString.charCodeAt(i);
    }

    const imageData = new ImageData(bytes, evt.width, evt.height);
    ctx.putImageData(imageData, evt.x0, evt.y0);

    tilesCompleted++;
    updateProgress(tilesCompleted, totalTiles);
}

function onRenderComplete() {
    const btn = document.getElementById("render-btn");
    btn.disabled = false;
    rendering = false;
    paused = false;

    const pauseBtn = document.getElementById("pause-btn");
    pauseBtn.style.display = "none";
    pauseBtn.textContent = "Pause";

    if (document.getElementById("progress-text").textContent.indexOf("Error") === -1) {
        if (tilesCompleted < totalTiles && totalTiles > 0) {
            btn.textContent = "Start Render";
            document.getElementById("progress-text").textContent =
                "Stopped (" + tilesCompleted + " / " + totalTiles + " tiles)";
        } else {
            btn.textContent = "Start Render";
            document.getElementById("progress-text").textContent = "Complete!";
            document.getElementById("denoise-controls").style.display = "block";
        }
    } else {
        btn.textContent = "Start Render";
    }
}

function onRenderError(msg) {
    console.error("Render error:", msg);
    document.getElementById("progress-text").textContent = "Error: " + msg;
}

function updateProgress(done, total) {
    const bar = document.getElementById("progress-bar");
    const text = document.getElementById("progress-text");
    if (total === 0) {
        bar.style.width = "0%";
        text.textContent = "Starting...";
        return;
    }
    const pct = (done / total * 100).toFixed(1);
    bar.style.width = pct + "%";
    text.textContent = done + " / " + total + " tiles (" + pct + "%)";
}

async function applyDenoise() {
    const method = document.getElementById("denoise-method").value;
    const btn = document.getElementById("denoise-btn");
    btn.disabled = true;
    btn.textContent = "Denoising...";

    const ok = await window.go.main.App.ApplyDenoise(method);

    btn.disabled = false;
    btn.textContent = "Denoise";
    if (!ok) {
        document.getElementById("progress-text").textContent = "Denoise failed (no image)";
    } else {
        document.getElementById("progress-text").textContent = "Denoised!";
    }
}
