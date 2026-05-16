#version 330

out vec4 fragColor;

uniform vec2 resolution;
uniform float time;

void main()
{
  vec2 fragCoord = gl_FragCoord.xy;

  mat2 rot = mat2(
                  cos(6.28 * time * 0.2), -sin(6.28 * time * 0.2),
                  sin(6.28 * time * 0.2), cos(6.28 * time * 0.2)
                  );
  vec2 uv = fragCoord / resolution;
  uv = rot * (uv * uv - 0.5);

  float r = sin(uv.x * 3 + 6.28 * time * 0.1 + 6.28) / 2 + 0.5;
  float g = (1 - cos(uv.y * 3 * 6.28 + time * 0.1)) / 2 + 0.5;
  float b = (uv.x + uv.y) / 4 * cos(6.28 * time * 0.1) + 0.5;

  fragColor = vec4(r, g, b, 1);
}
