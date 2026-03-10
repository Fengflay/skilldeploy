export default function Home() {
  return (
    <main className="min-h-screen flex flex-col items-center justify-center p-8">
      <h1 className="text-4xl font-bold mb-4">SkillDeploy</h1>
      <p className="text-xl text-gray-600 mb-8">
        Claude Code Skill Marketplace &amp; Deployment Platform
      </p>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 max-w-4xl">
        <Card
          title="Skill Marketplace"
          description="Browse 3000+ skills with vector search. Aggregate from ClawHub, GitHub, and custom uploads."
          href="/marketplace"
        />
        <Card
          title="Skill Packs"
          description="Pre-configured bundles for Web Dev, DevOps, AI, and more. Create your own packs."
          href="/packs"
        />
        <Card
          title="Deploy"
          description="Deploy via SSH, Docker, or Agent. Manage skills across all your machines."
          href="/deploy"
        />
      </div>
    </main>
  );
}

function Card({
  title,
  description,
  href,
}: {
  title: string;
  description: string;
  href: string;
}) {
  return (
    <a
      href={href}
      className="block p-6 border rounded-lg hover:border-blue-500 hover:shadow-md transition-all"
    >
      <h2 className="text-xl font-semibold mb-2">{title}</h2>
      <p className="text-gray-500 text-sm">{description}</p>
    </a>
  );
}
