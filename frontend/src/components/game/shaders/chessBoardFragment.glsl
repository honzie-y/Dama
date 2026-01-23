uniform sampler2D uTexture;

varying vec2 vUv;

void main() {

    vec2 flippedUv = vec2(1.0 - vUv.x, vUv.y);
    vec4 textureColor = texture2D(uTexture, flippedUv);

    gl_FragColor = textureColor;
}