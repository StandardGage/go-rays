let canvas, ctx;
let tilesCompleted = 0;
let totalTiles = 0;
let rendering = false;
let paused = false;
let zoomScale = 1;

// Local mirror of scene objects (for UI state)
let sceneObjects = [];

// ─── Init ─────────────────────────────────────────────────────────────────────

document.addEventListener("DOMContentLoaded", async () => {
    canvas = document.getElementById("render-canvas");
    ctx = canvas.getContext("2d");

    window.runtime.EventsOn("tile:complete", onTileComplete);
    window.runtime.EventsOn("render:complete", onRenderComplete);
    window.runtime.EventsOn("render:error", onRenderError);

    // Close dropdowns when clicking outside
    document.addEventListener("click", (e) => {
        if (!e.target.closest(".add-object-wrapper")) {
            document.getElementById("add-menu").style.display = "none";
            document.getElementById("preset-menu").style.display = "none";
        }
    });

    // Scroll-to-zoom on the canvas
    const canvasContainer = document.getElementById("canvas-container");
    canvasContainer.addEventListener("wheel", (e) => {
        e.preventDefault();
        const factor = e.deltaY < 0 ? 1.1 : 1 / 1.1;
        zoomScale = Math.max(0.1, Math.min(10, zoomScale * factor));
        applyCanvasZoom();
    }, { passive: false });

    await loadSceneState();
});

async function loadSceneState() {
    try {
        const [objects, env] = await Promise.all([
            window.go.main.App.GetSceneObjects(),
            window.go.main.App.GetEnvironment(),
        ]);
        sceneObjects = objects || [];
        document.getElementById("env-select").value = env || "sky_default";
        renderObjectList();
    } catch (e) {
        console.error("Failed to load scene state:", e);
    }
}

// ─── Environment ──────────────────────────────────────────────────────────────

async function setEnvironment(env) {
    await window.go.main.App.SetEnvironment(env);
}

// ─── Preset Scenes ────────────────────────────────────────────────────────────

function togglePresetMenu() {
    const menu = document.getElementById("preset-menu");
    document.getElementById("add-menu").style.display = "none";
    menu.style.display = menu.style.display === "none" ? "block" : "none";
}

async function loadPreset(name) {
    document.getElementById("preset-menu").style.display = "none";
    try {
        const result = await window.go.main.App.LoadPreset(name);
        sceneObjects = result.objects || [];

        // Update environment selector
        document.getElementById("env-select").value = result.environment || "sky_default";

        // Update camera inputs
        if (result.camera) {
            const c = result.camera;
            document.getElementById("cam-from-x").value = c.from[0];
            document.getElementById("cam-from-y").value = c.from[1];
            document.getElementById("cam-from-z").value = c.from[2];
            document.getElementById("cam-at-x").value = c.at[0];
            document.getElementById("cam-at-y").value = c.at[1];
            document.getElementById("cam-at-z").value = c.at[2];
            document.getElementById("cam-fov").value = c.fov;
        }

        renderObjectList();
    } catch (e) {
        console.error("Failed to load preset:", e);
    }
}

// ─── Add Object Menu ──────────────────────────────────────────────────────────

function toggleAddMenu() {
    const menu = document.getElementById("add-menu");
    document.getElementById("preset-menu").style.display = "none";
    menu.style.display = menu.style.display === "none" ? "block" : "none";
}

async function addBuiltinObject(type) {
    document.getElementById("add-menu").style.display = "none";
    try {
        const def = await window.go.main.App.AddBuiltinObject(type);
        sceneObjects.push(def);
        appendObjectCard(def);
    } catch (e) {
        console.error("Failed to add object:", e);
    }
}

async function loadObjFile() {
    document.getElementById("add-menu").style.display = "none";
    try {
        const def = await window.go.main.App.OpenAndAddObjFile();
        if (def && def.id) {
            sceneObjects.push(def);
            appendObjectCard(def);
        }
    } catch (e) {
        if (e && !String(e).includes("cancelled")) {
            console.error("Failed to load OBJ:", e);
        }
    }
}

// ─── Object List Rendering ────────────────────────────────────────────────────

function renderObjectList() {
    const list = document.getElementById("object-list");
    list.innerHTML = "";
    for (const def of sceneObjects) {
        appendObjectCard(def);
    }
}

function appendObjectCard(def) {
    const list = document.getElementById("object-list");
    const card = buildObjectCard(def);
    list.appendChild(card);
}

function buildObjectCard(def) {
    const card = document.createElement("div");
    card.className = "obj-card";
    card.dataset.id = def.id;

    // Header
    const header = document.createElement("div");
    header.className = "obj-card-header";
    header.innerHTML = `
        <span class="obj-toggle">▶</span>
        <span class="obj-type-badge obj-type-${def.type}">${def.type}</span>
        <span class="obj-name">${escHtml(def.name)}</span>
        <button class="obj-remove" title="Remove">×</button>
    `;
    header.querySelector(".obj-remove").addEventListener("click", (e) => {
        e.stopPropagation();
        removeObject(def.id);
    });
    header.addEventListener("click", () => toggleCard(card));
    card.appendChild(header);

    // Body
    const body = document.createElement("div");
    body.className = "obj-body";
    body.innerHTML = buildCardBodyHTML(def);
    card.appendChild(body);

    // Wire up inputs to auto-save on change
    wireCardInputs(card, def);

    return card;
}

function buildCardBodyHTML(def) {
    const mat = def.material || {};
    const matType = mat.type || "lambertian";
    const matColor = rgbToHex(mat.color || [0.5, 0.5, 0.5]);

    // Triangle is entirely different — skip transform, show vertex positions
    if (def.type === "triangle") {
        const vv = def.vertices || [[0,0,0],[1,0,0],[0,1,0]];
        return `
            <div class="card-section-label">Vertices</div>
            ${[0,1,2].map(i => `
            <div class="prop-stack">
                <span class="prop-label">V${i}</span>
                <div class="xyz-row">
                    <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="v${i}x" type="number" value="${vv[i][0]}" step="0.1"></div>
                    <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="v${i}y" type="number" value="${vv[i][1]}" step="0.1"></div>
                    <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="v${i}z" type="number" value="${vv[i][2]}" step="0.1"></div>
                </div>
            </div>`).join("")}

            <div class="card-section-label">Material</div>
            <div class="prop-row">
                <label>Type</label>
                <select class="card-input mat-input" data-mat="type">
                    <option value="lambertian" ${matType==="lambertian"?"selected":""}>Lambertian</option>
                    <option value="metal" ${matType==="metal"?"selected":""}>Metal</option>
                    <option value="dielectric" ${matType==="dielectric"?"selected":""}>Dielectric</option>
                    <option value="emissive" ${matType==="emissive"?"selected":""}>Emissive</option>
                </select>
            </div>
            <div class="mat-params">${buildMatParamsHTML(matType, matColor, mat)}</div>
        `;
    }

    let typeSpecific = "";
    if (def.type === "sphere") {
        typeSpecific = `
            <div class="prop-row">
                <label>Radius</label>
                <input class="card-input" data-field="radius" type="number" value="${def.radius || 0.5}" step="0.1" min="0.01">
            </div>`;
    } else if (def.type === "box") {
        typeSpecific = `
            <div class="prop-stack">
                <span class="prop-label">Size</span>
                <div class="xyz-row">
                    <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="size0" type="number" value="${(def.size||[1,1,1])[0]}" step="0.1" min="0.01"></div>
                    <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="size1" type="number" value="${(def.size||[1,1,1])[1]}" step="0.1" min="0.01"></div>
                    <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="size2" type="number" value="${(def.size||[1,1,1])[2]}" step="0.1" min="0.01"></div>
                </div>
            </div>`;
    } else if (def.type === "rect") {
        typeSpecific = `
            <div class="prop-stack">
                <span class="prop-label">Size</span>
                <div class="xyz-row">
                    <div class="xyz-field"><span class="xyz-axis">W</span><input class="card-input" data-field="size0" type="number" value="${(def.size||[1,0,1])[0]}" step="0.1" min="0.01"></div>
                    <div class="xyz-field"><span class="xyz-axis">H</span><input class="card-input" data-field="size2" type="number" value="${(def.size||[1,0,1])[2]}" step="0.1" min="0.01"></div>
                </div>
            </div>`;
    }

    return `
        <div class="card-section-label">Transform</div>
        <div class="prop-stack">
            <span class="prop-label">Position</span>
            <div class="xyz-row">
                <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="pos0" type="number" value="${(def.position||[0,0,0])[0]}" step="0.1"></div>
                <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="pos1" type="number" value="${(def.position||[0,0,0])[1]}" step="0.1"></div>
                <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="pos2" type="number" value="${(def.position||[0,0,0])[2]}" step="0.1"></div>
            </div>
        </div>
        <div class="prop-stack">
            <span class="prop-label">Rotation (degrees)</span>
            <div class="xyz-row">
                <div class="xyz-field"><span class="xyz-axis">X</span><input class="card-input" data-field="rot0" type="number" value="${(def.rotation||[0,0,0])[0]}" step="5"></div>
                <div class="xyz-field"><span class="xyz-axis">Y</span><input class="card-input" data-field="rot1" type="number" value="${(def.rotation||[0,0,0])[1]}" step="5"></div>
                <div class="xyz-field"><span class="xyz-axis">Z</span><input class="card-input" data-field="rot2" type="number" value="${(def.rotation||[0,0,0])[2]}" step="5"></div>
            </div>
        </div>
        <div class="prop-row">
            <label>Scale</label>
            <input class="card-input" data-field="scale" type="number" value="${def.scale || 1}" step="0.1" min="0.001">
        </div>
        ${typeSpecific}

        <div class="card-section-label">Material</div>
        <div class="prop-row">
            <label>Type</label>
            <select class="card-input mat-input" data-mat="type">
                <option value="lambertian" ${matType==="lambertian"?"selected":""}>Lambertian</option>
                <option value="metal" ${matType==="metal"?"selected":""}>Metal</option>
                <option value="dielectric" ${matType==="dielectric"?"selected":""}>Dielectric</option>
                <option value="emissive" ${matType==="emissive"?"selected":""}>Emissive</option>
            </select>
        </div>
        <div class="mat-params">
            ${buildMatParamsHTML(matType, matColor, mat)}
        </div>
    `;
}

function buildMatParamsHTML(matType, matColor, mat) {
    if (matType === "lambertian") {
        return `<div class="prop-row"><label>Color</label><input class="card-input mat-input" data-mat="color" type="color" value="${matColor}"></div>`;
    } else if (matType === "metal") {
        return `<div class="prop-row"><label>Color</label><input class="card-input mat-input" data-mat="color" type="color" value="${matColor}"></div>
                <div class="prop-row"><label>Fuzz</label><input class="card-input mat-input" data-mat="fuzz" type="number" value="${(mat&&mat.fuzz)||0}" step="0.05" min="0" max="1"></div>`;
    } else if (matType === "dielectric") {
        return `<div class="prop-row"><label>IOR</label><input class="card-input mat-input" data-mat="refIdx" type="number" value="${(mat&&mat.refIdx)||1.5}" step="0.1" min="1"></div>`;
    } else if (matType === "emissive") {
        return `<div class="prop-row"><label>Color</label><input class="card-input mat-input" data-mat="color" type="color" value="${matColor}"></div>
                <div class="prop-row"><label>Intensity</label><input class="card-input mat-input" data-mat="intensity" type="number" value="${(mat&&mat.intensity)||5}" step="0.5" min="0"></div>`;
    }
    return "";
}

function wireCardInputs(card, def) {
    // Get the current def from local array (by ref via ID)
    function getDef() {
        return sceneObjects.find(o => o.id === def.id);
    }

    // Collect all inputs and set up change handlers
    card.querySelectorAll(".card-input").forEach(input => {
        input.addEventListener("change", () => {
            const d = getDef();
            if (!d) return;
            applyInputToDef(input, d);

            // If material type changed, rebuild mat-params section
            if (input.dataset.mat === "type") {
                const matParamsDiv = card.querySelector(".mat-params");
                const matType = d.material.type;
                const matColor = rgbToHex(d.material.color || [0.5, 0.5, 0.5]);
                matParamsDiv.innerHTML = buildMatParamsHTML(matType, matColor, d.material);
                // Re-wire new inputs
                matParamsDiv.querySelectorAll(".card-input").forEach(inp => {
                    inp.addEventListener("change", () => {
                        const dd = getDef();
                        if (!dd) return;
                        applyInputToDef(inp, dd);
                        syncObject(dd);
                    });
                });
            }

            syncObject(d);
        });
    });
}

function applyInputToDef(input, def) {
    const field = input.dataset.field;
    const mat = input.dataset.mat;

    if (field) {
        const val = parseFloat(input.value);
        switch (field) {
            case "pos0": def.position[0] = val; break;
            case "pos1": def.position[1] = val; break;
            case "pos2": def.position[2] = val; break;
            case "rot0": def.rotation[0] = val; break;
            case "rot1": def.rotation[1] = val; break;
            case "rot2": def.rotation[2] = val; break;
            case "scale": def.scale = val; break;
            case "radius": def.radius = val; break;
            case "size0": def.size[0] = val; break;
            case "size1": def.size[1] = val; break;
            case "size2": def.size[2] = val; break;
            // Triangle vertex fields
            case "v0x": def.vertices[0][0] = val; break;
            case "v0y": def.vertices[0][1] = val; break;
            case "v0z": def.vertices[0][2] = val; break;
            case "v1x": def.vertices[1][0] = val; break;
            case "v1y": def.vertices[1][1] = val; break;
            case "v1z": def.vertices[1][2] = val; break;
            case "v2x": def.vertices[2][0] = val; break;
            case "v2y": def.vertices[2][1] = val; break;
            case "v2z": def.vertices[2][2] = val; break;
        }
    } else if (mat) {
        if (!def.material) def.material = {};
        switch (mat) {
            case "type":
                def.material.type = input.value;
                break;
            case "color":
                def.material.color = hexToRgb(input.value);
                break;
            case "fuzz":
                def.material.fuzz = parseFloat(input.value);
                break;
            case "refIdx":
                def.material.refIdx = parseFloat(input.value);
                break;
            case "intensity":
                def.material.intensity = parseFloat(input.value);
                break;
        }
    }
}

async function syncObject(def) {
    try {
        await window.go.main.App.UpdateObject(def);
    } catch (e) {
        console.error("UpdateObject failed:", e);
    }
}

function toggleCard(card) {
    const isExpanded = card.classList.toggle("expanded");
    card.querySelector(".obj-toggle").textContent = isExpanded ? "▼" : "▶";
}

async function removeObject(id) {
    try {
        await window.go.main.App.RemoveObject(id);
        sceneObjects = sceneObjects.filter(o => o.id !== id);
        const card = document.querySelector(`.obj-card[data-id="${id}"]`);
        if (card) card.remove();
    } catch (e) {
        console.error("RemoveObject failed:", e);
    }
}

function applyCanvasZoom() {
    canvas.style.width  = Math.round(canvas.width  * zoomScale) + "px";
    canvas.style.height = Math.round(canvas.height * zoomScale) + "px";
}

// ─── Render ───────────────────────────────────────────────────────────────────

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
        width:           parseInt(document.getElementById("width-input").value) || 400,
        height:          parseInt(document.getElementById("height-input").value) || 400,
        samplesPerPixel: parseInt(document.getElementById("spp-input").value) || 100,
        maxDepth:        parseInt(document.getElementById("depth-input").value) || 30,
        tileSize:        parseInt(document.getElementById("tile-input").value) || 16,
        camera: {
            from: [
                parseFloat(document.getElementById("cam-from-x").value) || 0,
                parseFloat(document.getElementById("cam-from-y").value) || 0,
                parseFloat(document.getElementById("cam-from-z").value) || 0,
            ],
            at: [
                parseFloat(document.getElementById("cam-at-x").value) || 0,
                parseFloat(document.getElementById("cam-at-y").value) || 0,
                parseFloat(document.getElementById("cam-at-z").value) || 0,
            ],
            fov: parseFloat(document.getElementById("cam-fov").value) || 55,
        },
    };

    canvas.width = config.width;
    canvas.height = config.height;
    zoomScale = 1;
    canvas.style.width  = "";
    canvas.style.height = "";
    ctx.fillStyle = "#000";
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    const btn = document.getElementById("render-btn");
    btn.textContent = "Stop Render";
    btn.disabled = false;
    rendering = true;
    paused = false;

    const pauseBtn = document.getElementById("pause-btn");
    pauseBtn.textContent = "Pause";
    pauseBtn.style.display = "inline-block";

    tilesCompleted = 0;
    updateProgress(0, 0);
    document.getElementById("denoise-controls").style.display = "none";

    const info = await window.go.main.App.StartRender(config);
    if (info.error) {
        document.getElementById("progress-text").textContent = "Error: " + info.error;
        rendering = false;
        btn.textContent = "Start Render";
        pauseBtn.style.display = "none";
        return;
    }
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
    text.textContent = done + " / " + total + " (" + pct + "%)";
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

// ─── Helpers ──────────────────────────────────────────────────────────────────

function rgbToHex(rgb) {
    if (!rgb || rgb.length < 3) return "#808080";
    const r = Math.round(Math.min(1, rgb[0]) * 255);
    const g = Math.round(Math.min(1, rgb[1]) * 255);
    const b = Math.round(Math.min(1, rgb[2]) * 255);
    return "#" + ((1 << 24) | (r << 16) | (g << 8) | b).toString(16).slice(1);
}

function hexToRgb(hex) {
    const n = parseInt(hex.slice(1), 16);
    return [
        ((n >> 16) & 0xff) / 255,
        ((n >> 8) & 0xff) / 255,
        (n & 0xff) / 255,
    ];
}

function escHtml(s) {
    return String(s)
        .replace(/&/g, "&amp;")
        .replace(/</g, "&lt;")
        .replace(/>/g, "&gt;")
        .replace(/"/g, "&quot;");
}
