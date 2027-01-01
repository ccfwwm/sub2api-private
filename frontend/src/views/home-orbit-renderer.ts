// Solar System Scope Earth maps, CC BY 4.0. Resized and compressed.
// https://www.solarsystemscope.com/textures/
import dayMap from '@/assets/landing/orbit/day.webp'
import cloudMap from '@/assets/landing/orbit/cloud.webp'

export interface Globe {
  setRunning(run: boolean): void;
  turn(yaw: number, pitch: number): void;
  dispose(): void;
}

const tau = Math.PI * 2;
const radians = Math.PI / 180;
const initialLongitude = 98 * radians;
const vertex = `
  attribute vec2 position;
  varying vec2 screen;
  void main() {
    screen = position;
    gl_Position = vec4(position, 0., 1.);
  }
`;
const fragment = `
  #ifdef GL_FRAGMENT_PRECISION_HIGH
  precision highp float;
  #else
  precision mediump float;
  #endif
  varying vec2 screen;
  uniform sampler2D dayMap, cloudMap;
  uniform vec3 rotation;
  uniform float feather;
  const float pi = 3.14159265;
  void main() {
    vec2 v = (screen + vec2(0., .01)) / .872;
    float radius = length(v);
    if (radius >= 1.12) {
      gl_FragColor = vec4(0.);
      return;
    }
    float z = sqrt(max(0., 1. - dot(v, v)));
    vec3 n = vec3(v, z);
    vec2 a = mat2(.967, -.255, .255, .967) * v;
    float cosPitch = cos(rotation.z);
    float sinPitch = sin(rotation.z);
    float north = clamp(a.y * cosPitch + z * sinPitch, -1., 1.);
    float longitude = atan(a.x, cosPitch * z - sinPitch * a.y);
    vec2 uv = vec2(.5 + longitude / (2. * pi), .5 - asin(north) / pi);
    vec3 sun = normalize(vec3(-.49, .37, .86));
    float irradiance = max(dot(n, sun), 0.);
    float shadow = smoothstep(-.24, .65, dot(n, sun));
    vec3 surface = texture2D(dayMap, uv + vec2(rotation.x, 0.), -.4).rgb;
    float cloud = texture2D(cloudMap, uv + vec2(rotation.y, 0.), -.25).r;
    float opacity = smoothstep(.07, .80, cloud) * .84;
    vec3 relief = mix(surface, vec3(.88, .94, 1.), opacity);
    float ocean = smoothstep(.04, .26, surface.b - surface.r) * (1. - opacity);
    float glint = pow(max(dot(n, normalize(sun + vec3(0., 0., 1.))), 0.), 27.) * ocean;
    vec3 dusk = vec3(.14, .18, .29) * relief;
    vec3 lit = relief * (.58 + .54 * irradiance) + vec3(.14, .18, .20) * glint;
    float fresnel = pow(1. - z, 3.3);
    vec3 atmosphere = vec3(.40, .72, .98) * fresnel * (.28 + .50 * irradiance);
    float disk = 1. - smoothstep(1. - feather, 1. + feather, radius);
    vec3 rgb = mix(dusk, lit, shadow) + atmosphere;
    float glow = exp(-max(0., radius - 1.) * 27.) * (.17 + .38 * max(0., dot(normalize(v + .0001), sun.xy)));
    glow *= 1. - smoothstep(1.07, 1.12, radius);
    float alpha = disk + glow * (1. - disk);
    vec3 premultiplied = rgb * disk + vec3(.19, .45, .73) * (alpha - disk);
    gl_FragColor = vec4(premultiplied, alpha);
  }
`;

function loadImage(url: string) {
  const image = new Image();
  image.fetchPriority = 'low';
  image.src = url;
  return image.decode().then(() => image);
}

// The same two small textures are reused when switching between the three pages.
// A failed fetch must not poison the next mount.
let maps: Promise<HTMLImageElement[]> | undefined;
function loadMaps() {
  return maps ??= Promise.all([loadImage(dayMap), loadImage(cloudMap)]).catch(error => {
    maps = undefined;
    throw error;
  });
}

function compile(gl: WebGLRenderingContext, type: number, source: string) {
  const shader = gl.createShader(type);
  if (!shader) throw new Error('Could not allocate a globe shader');
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    throw new Error(gl.getShaderInfoLog(shader) ?? 'Could not compile the globe shader');
  }
  return shader;
}

async function createPlanet(canvas: HTMLCanvasElement) {
  const context = canvas.getContext('webgl', { alpha: true, premultipliedAlpha: true, antialias: false });
  if (!context) return null;
  const gl = context;
  const assets = await loadMaps();
  if (!canvas.isConnected || gl.isContextLost()) return null;
  const program = gl.createProgram();
  if (!program) throw new Error('Could not allocate the globe program');
  const vertexShader = compile(gl, gl.VERTEX_SHADER, vertex);
  const fragmentShader = compile(gl, gl.FRAGMENT_SHADER, fragment);
  gl.attachShader(program, vertexShader);
  gl.attachShader(program, fragmentShader);
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    throw new Error(gl.getProgramInfoLog(program) ?? 'Could not link the globe shaders');
  }
  gl.useProgram(program);
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1,-1, 1,-1, -1,1, 1,1]), gl.STATIC_DRAW);
  const position = gl.getAttribLocation(program, 'position');
  gl.enableVertexAttribArray(position);
  gl.vertexAttribPointer(position, 2, gl.FLOAT, false, 0, 0);
  const textures = assets.map((image, index) => {
    gl.activeTexture(gl.TEXTURE0 + index);
    const texture = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, texture);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, image);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
    gl.generateMipmap(gl.TEXTURE_2D);
    gl.uniform1i(gl.getUniformLocation(program, index === 0 ? 'dayMap' : 'cloudMap'), index);
    return texture;
  });
  const rotation = gl.getUniformLocation(program, 'rotation');
  const soften = gl.getUniformLocation(program, 'feather');
  function resize() {
    const cssSize = canvas.parentElement?.clientWidth ?? 0;
    const pixels = Math.min(770, Math.max(192, Math.round(cssSize * Math.min(devicePixelRatio, 1.65))));
    if (canvas.width === pixels && canvas.height === pixels) return;
    canvas.width = pixels;
    canvas.height = pixels;
    gl.viewport(0, 0, pixels, pixels);
    gl.uniform1f(soften, 2.1 / pixels);
  }
  const paint = (elapsed: number, yaw = 0, pitch = 0) => {
    const spin = ((initialLongitude - yaw) / tau + elapsed / 58000) % 1;
    gl.uniform3f(rotation, spin, (spin + elapsed / 310000) % 1, 19 * radians + pitch);
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
  };
  resize();
  paint(0);
  function dispose() {
    for (const texture of textures) gl.deleteTexture(texture);
    gl.deleteBuffer(buffer);
    gl.deleteProgram(program);
    gl.deleteShader(vertexShader);
    gl.deleteShader(fragmentShader);
  }
  return { paint, resize, dispose };
}

function makeOrbit(stage: HTMLElement) {
  const satellites = [...stage.querySelectorAll<HTMLElement>('.satellite')].map(element => {
    const angle = Number(element.dataset.angle) * radians;
    return { element, angle, x: Math.cos(angle), y: Math.sin(angle) };
  });
  const moons = [...stage.querySelectorAll<HTMLElement>('.orbit-moon')];
  let width = stage.clientWidth;
  let height = stage.clientHeight;
  const resize = typeof ResizeObserver === 'undefined' ? undefined : new ResizeObserver(([entry]) => {
    width = entry.contentRect.width;
    height = entry.contentRect.height;
  });
  resize?.observe(stage);
  function draw(elapsed: number) {
    const phase = elapsed * tau / 112000;
    for (const { element, angle, x, y } of satellites) {
      const heading = angle + phase;
      const vertical = Math.sin(heading);
      const depth = (vertical + 1) * .5;
      const dx = (Math.cos(heading) - x) * width * .44;
      const dy = (vertical - y) * height * .35;
      // Transform the composited badge as a whole, without invalidating
      // inherited custom properties in all of its descendants every frame.
      element.style.transform = `translate3d(calc(-50% + ${dx.toFixed(2)}px),calc(-50% + ${dy.toFixed(2)}px),0) scale(${(.86 + depth * .23).toFixed(3)})`;
      element.style.opacity = (.70 + depth * .30).toFixed(2);
      element.style.zIndex = vertical < 0 ? '1' : '4';
    }
    moons.forEach((moon, index) => {
      const angle = elapsed * tau / (index ? 24000 : 34000) + (index ? 2.55 : .59);
      const vertical = Math.sin(angle);
      const dx = Math.cos(angle) * width * (index ? .238 : .44);
      const dy = vertical * height * (index ? .1625 : .35);
      moon.style.transform = `translate3d(calc(-50% + ${dx.toFixed(2)}px),calc(-50% + ${dy.toFixed(2)}px),0)`;
      moon.style.zIndex = vertical < 0 ? '1' : '4';
    });
  }
  return { draw, dispose: () => resize?.disconnect() };
}

export async function createGlobe(
  canvas: HTMLCanvasElement,
  stage: HTMLElement,
  onPlanetAvailability: (available: boolean) => void,
): Promise<Globe> {
  let planet = await createPlanet(canvas).catch(() => null);
  const orbit = makeOrbit(stage);
  let elapsed = 0;
  let last = 0;
  let nextDraw = 0;
  let active = false;
  let frame = 0;
  let turnFrame = 0;
  let yaw = 0;
  let pitch = 0;
  const smallScreen = window.matchMedia('(max-width: 860px)');
  const container = canvas.parentElement;
  const resize = typeof ResizeObserver !== 'undefined' && container
    ? new ResizeObserver(() => {
        planet?.resize();
        planet?.paint(elapsed, yaw, pitch);
      })
    : undefined;
  if (container) resize?.observe(container);
  onPlanetAvailability(Boolean(planet));

  const onContextLost = () => {
    planet = null;
    onPlanetAvailability(false);
  };
  canvas.addEventListener('webglcontextlost', onContextLost);

  function step(time: number) {
    if (!active) return;
    if (last) elapsed += Math.min(70, time - last);
    else nextDraw = time;
    last = time;
    if (time + .75 >= nextDraw) {
      const framePeriod = 1000 / (smallScreen.matches ? 24 : 30);
      orbit.draw(elapsed);
      planet?.paint(elapsed, yaw, pitch);
      nextDraw = time - ((time - nextDraw) % framePeriod) + framePeriod;
    }
    frame = requestAnimationFrame(step);
  }

  return {
    setRunning(run) {
      if (active === run) return;
      active = run;
      if (run) {
        last = 0;
        frame = requestAnimationFrame(step);
      } else {
        cancelAnimationFrame(frame);
      }
    },
    turn(deltaYaw, deltaPitch) {
      if (!planet) return;
      yaw = (yaw + deltaYaw) % tau;
      pitch = Math.max(-1.10, Math.min(.82, pitch + deltaPitch));
      if (turnFrame) return;
      turnFrame = requestAnimationFrame(() => {
        turnFrame = 0;
        planet?.paint(elapsed, yaw, pitch);
      });
    },
    dispose() {
      active = false;
      cancelAnimationFrame(frame);
      cancelAnimationFrame(turnFrame);
      canvas.removeEventListener('webglcontextlost', onContextLost);
      resize?.disconnect();
      orbit.dispose();
      planet?.dispose();
    },
  };
}
