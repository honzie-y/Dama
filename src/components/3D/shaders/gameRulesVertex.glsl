varying vec2 vUv;

uniform float Pi;
uniform float uWidth;
uniform float uPosition;

void main() {

    vec3 pos = position;

    float radius = 0.01;

    float curBigRadius = radius * (2.575 + uPosition);

    if(position.x < uPosition) {

        radius *= 2.575 + position.x;
        float left = mod(uPosition, 1.0);

        pos.x = radius * cos((position.x + (0.75 - left))* Pi * 2.0) - 2.575 + uPosition;
        pos.z = radius * sin((position.x + (0.75 - left))* Pi * 2.0) + curBigRadius;
    } else {
        pos.x = position.x  - 2.575;
    }
    
    vec4 modelPosition = modelMatrix * vec4(pos, 1.0);
    vec4 viewPosition = viewMatrix * modelPosition;
    vec4 projectionPosition = projectionMatrix * viewPosition;
    gl_Position = projectionPosition;

    // varyings
    vUv = uv;
}