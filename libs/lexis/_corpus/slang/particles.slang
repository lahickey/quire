// particles.slang - a compute pass that moves particles, and the pass that draws them.
import slang;

#define GROUP_SIZE 64
#define TAU 6.28318530718

static const float kDrag = 0.98;
static const uint kDead = 0xFFFFFFFFu;

struct Particle
{
    float3 position;
    float3 velocity;
    float life;
    uint colour;
};

/* A force is anything that can say how it pushes on a point. */
interface IForce
{
    associatedtype State : IDefaultInitializable;

    float3 at(float3 position, inout State state);
}

struct Gravity : IForce
{
    struct State : IDefaultInitializable { __init() {} }

    float3 g;

    __init(float strength) { g = float3(0.0, -strength, 0.0); }

    float3 at(float3 position, inout State state) { return g; }
}

struct Vortex : IForce
{
    struct State : IDefaultInitializable
    {
        uint visits;
        __init() { visits = 0; }
    }

    float3 centre;
    float spin;

    property float turns
    {
        get { return spin / TAU; }
        set { spin = newValue * TAU; }
    }

    float3 at(float3 position, inout State state)
    {
        float3 away = position - centre;
        state.visits++;
        return cross(away, float3(0, 1, 0)) * spin / max(dot(away, away), 1e-3f);
    }
}

extension Particle
{
    bool alive() { return this.life > 0.0 && colour != kDead; }

    [mutating]
    void step<F : IForce>(F force, float dt)
    {
        F.State state = F.State();
        velocity = (velocity + force.at(position, state) * dt) * kDrag;
        position += velocity * dt;
        life -= dt;
    }
}

struct Frame
{
    float4x4 viewProjection;
    float2 viewport;
    float dt;
    uint count;
};

[[vk::binding(0, 0)]] ConstantBuffer<Frame> frame;
[[vk::binding(1, 0)]] RWStructuredBuffer<Particle> particles;
[[vk::binding(2, 0)]] Texture2D<float4> sprite : register(t0);
[[vk::binding(3, 0)]] SamplerState linearClamp : register(s0);

groupshared uint living;

[shader("compute")]
[numthreads(GROUP_SIZE, 1, 1)]
void simulate(uint3 id : SV_DispatchThreadID, uint local : SV_GroupIndex)
{
    if (local == 0)
        living = 0;
    GroupMemoryBarrierWithGroupSync();

    if (id.x >= frame.count || !particles[id.x].alive())
        return;

    let gravity = Gravity(9.81);
    var vortex = Vortex();
    vortex.centre = float3(0.0);
    vortex.turns = 0.25;

    [unroll]
    for (int i = 0; i < 2; ++i)
    {
        particles[id.x].step(gravity, frame.dt * 0.5);
        particles[id.x].step(vortex, frame.dt * 0.5);
    }
    InterlockedAdd(living, 1u);
}

struct Varyings
{
    float4 position : SV_Position;
    float2 uv : TEXCOORD0;
    nointerpolation uint colour : COLOR0;
};

func unpack(uint rgba) -> float4
{
    return float4((uint4(rgba) >> uint4(0, 8, 16, 24)) & 0xFF) / 255.0;
}

[shader("vertex")]
Varyings vertexMain(uint vertex : SV_VertexID, uint instance : SV_InstanceID)
{
    Particle p = particles[instance];
    float2 corner = float2(vertex & 1, vertex >> 1);

    Varyings v;
    v.position = mul(frame.viewProjection, float4(p.position, 1.0));
    v.position.xy += (corner * 2.0 - 1.0) * 8.0 / frame.viewport * v.position.w;
    v.uv = corner;
    v.colour = p.colour;
    return v;
}

[shader("fragment")]
float4 fragmentMain(Varyings v) : SV_Target
{
    float4 texel = sprite.Sample(linearClamp, v.uv);
    if (texel.a < 0.01)
        discard;
    return texel * unpack(v.colour);
}

// Differentiable, so that a target height can be solved for.
[Differentiable]
float height(float speed, no_diff float t)
{
    return speed * t - 0.5 * 9.81 * t * t;
}

float slope(float speed, float t)
{
    return fwd_diff(height)(diffPair(speed, 1.0), t).d;
}
