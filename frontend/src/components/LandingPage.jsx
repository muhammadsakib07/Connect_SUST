import "./LandingPage.css";

const iconShapes = {
  general: (
    <>
      <rect x="4" y="4" width="6" height="6" rx="1" />
      <rect x="14" y="4" width="6" height="6" rx="1" />
      <rect x="4" y="14" width="6" height="6" rx="1" />
      <rect x="14" y="14" width="6" height="6" rx="1" />
    </>
  ),
  marketplace: (
    <>
      <path d="M4 10h16v11H4zM3 10l2-6h14l2 6" />
      <path d="M9 21v-7h6v7M3 10a3 3 0 0 0 6 0 3 3 0 0 0 6 0 3 3 0 0 0 6 0" />
    </>
  ),
  lost: (
    <>
      <circle cx="10.8" cy="10.8" r="6.8" />
      <path d="m16 16 4 4" />
    </>
  ),
  housing: (
    <>
      <path d="M4 21V4h12v17M16 11h4v10M2 21h20" />
      <path d="M8 8h1m4 0h1M8 12h1m4 0h1M8 16h1m4 0h1" />
    </>
  ),
  giveaway: (
    <>
      <path d="M3 10h18v11H3zM2 6h20v4H2zM12 6v15" />
      <path d="M12 6H8.5a2.5 2.5 0 1 1 2.5-2.5V6Zm0 0h3.5a2.5 2.5 0 1 0-2.5-2.5V6Z" />
    </>
  ),
  services: (
    <>
      <path d="M14.5 6.5a5 5 0 0 0-6.8 6.8L3 18l3 3 4.7-4.7a5 5 0 0 0 6.8-6.8L14 13l-3-3 3.5-3.5Z" />
    </>
  ),
  search: (
    <>
      <circle cx="10.8" cy="10.8" r="6.8" />
      <path d="m16 16 4 4" />
    </>
  ),
  post: (
    <>
      <path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9Z" />
      <path d="M14 3v6h6M8 13h8m-8 4h8" />
    </>
  ),
  conversation: (
    <>
      <path d="M20 11.5a7.5 7.5 0 0 1-7.5 7.5H6l-3 2v-6.5A7.5 7.5 0 1 1 20 11.5Z" />
      <path d="M8 11h.01M12 11h.01M16 11h.01" />
    </>
  ),
};

const categories = [
  {
    id: "1",
    slug: "general",
    icon: "general",
    title: "General",
    description: "Share questions, updates, and useful information with campus.",
  },
  {
    id: "3",
    slug: "marketplace",
    icon: "marketplace",
    title: "Marketplace",
    description: "Browse and share useful items with the SUST community.",
  },
  {
    id: "2",
    slug: "lost-found",
    icon: "lost",
    title: "Lost & Found",
    description: "Post about lost belongings or help return items to students.",
  },
  {
    id: "4",
    slug: "to-let",
    icon: "housing",
    title: "To-Let",
    description: "Find housing posts and share accommodation information.",
  },
  {
    id: "6",
    slug: "services",
    icon: "services",
    title: "Services",
    description: "Discover or share services with students around SUST.",
  },
  {
    id: "5",
    slug: "give-away",
    icon: "giveaway",
    title: "Give Away",
    description: "Offer useful items to classmates in the community.",
  },
];

const steps = [
  {
    number: "01",
    title: "Sign in to explore",
    description: "Browse campus posts and use categories or search to find what matters.",
  },
  {
    number: "02",
    title: "Share what you need",
    description: "Create a post in the category that best fits your update.",
  },
  {
    number: "03",
    title: "Join the conversation",
    description: "Like and comment on posts, and get notified about interactions.",
  },
];

const productFeatures = [
  {
    icon: "search",
    title: "Find relevant posts",
    description: "Search post titles and descriptions, or browse by campus category.",
  },
  {
    icon: "post",
    title: "Manage your posts",
    description: "Create, edit, close, and update the status of your own posts.",
  },
  {
    icon: "conversation",
    title: "Stay in the conversation",
    description: "Like and comment on posts, with notifications for activity on your posts.",
  },
];

function LandingIcon({ name, className }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {iconShapes[name]}
    </svg>
  );
}

export default function LandingPage({
  onLogin,
  onJoin,
  onExplore,
}) {
  return (
    <div className="landing-page" id="landing-top">
      <figure className="landing-campus-hero">
        <img
          src="/images/sust-campus.png"
          alt="Campus entrance and greenery at Shahjalal University of Science and Technology"
          fetchPriority="high"
        />
      </figure>

      <header className="landing-header">
        <a className="landing-brand" href="#landing-top" aria-label="Connect SUST home">
          <img className="landing-brand-logo" src="/images/logo.png" alt="" />
          <span>Connect SUST</span>
        </a>
        <nav className="landing-nav" aria-label="Main navigation">
          <a href="#how-it-works">How it works</a>
          <a href="#categories">Categories</a>
          <a href="#features">Features</a>
        </nav>
        <div className="landing-header-actions">
          <button type="button" className="landing-login" onClick={onLogin}>
            Log in
          </button>
          <button type="button" className="landing-join" onClick={onJoin}>
            Sign up
          </button>
        </div>
      </header>

      <main>
        <section className="landing-hero">
          <div className="landing-hero-copy">
            <div className="landing-eyebrow">
              <span aria-hidden="true" />
              The SUST student community
            </div>
            <h1>
              Your campus community,
              <span> connected.</span>
            </h1>
            <p>
              Connect SUST brings campus updates, useful items, lost and found,
              and student conversations together in one place.
            </p>
            <div className="landing-hero-actions">
              <button type="button" className="landing-join" onClick={onJoin}>
                Sign up <span aria-hidden="true">→</span>
              </button>
              <button
                type="button"
                className="landing-explore"
                onClick={() => onExplore("")}
              >
                Explore community
              </button>
            </div>
          </div>
        </section>

        <section className="landing-how" id="how-it-works">
          <div className="landing-section-heading">
            <span className="landing-section-kicker">HOW CONNECTSUST WORKS</span>
            <h2>Campus connection, made simple.</h2>
            <p>Discover what’s happening, share useful posts, and take part.</p>
          </div>
          <div className="landing-steps">
            {steps.map((step) => (
              <article className="landing-step" key={step.number}>
                <span className="landing-step-number">{step.number}</span>
                <div>
                  <h3>{step.title}</h3>
                  <p>{step.description}</p>
                </div>
              </article>
            ))}
          </div>
        </section>

        <section className="landing-categories" id="categories">
          <div className="landing-section-heading">
            <span className="landing-section-kicker">BUILT AROUND CAMPUS LIFE</span>
            <h2>Find the right place for your post.</h2>
            <p>
              Explore the spaces students already use to share and find useful
              campus information.
            </p>
          </div>
          <div className="landing-category-grid">
            {categories.map((category) => (
              <article className="landing-category-card" key={category.id}>
                <span className="landing-category-icon">
                  <LandingIcon name={category.icon} />
                </span>
                <div className="landing-category-copy">
                  <h3>{category.title}</h3>
                  <p>{category.description}</p>
                </div>
                <button
                  type="button"
                  onClick={() => onExplore(category.id, category.title, category.slug)}
                  aria-label={`Explore ${category.title} posts`}
                >
                  <span>Explore</span>
                  <span aria-hidden="true">→</span>
                </button>
              </article>
            ))}
          </div>
        </section>

        <section className="landing-product" id="features">
          <div className="landing-section-heading">
            <span className="landing-section-kicker">USEFUL COMMUNITY TOOLS</span>
            <h2>Everything you need to stay connected.</h2>
            <p>Practical features for sharing, finding, and responding to posts.</p>
          </div>
          <div className="landing-product-grid">
            {productFeatures.map((feature) => (
              <article className="landing-product-item" key={feature.title}>
                <span className="landing-product-icon">
                  <LandingIcon name={feature.icon} />
                </span>
                <div>
                  <h3>{feature.title}</h3>
                  <p>{feature.description}</p>
                </div>
              </article>
            ))}
          </div>
        </section>

        <section className="landing-cta">
          <div>
            <span className="landing-section-kicker">YOUR SUST COMMUNITY</span>
            <h2>Make campus life a little more connected.</h2>
            <p>Sign up to share posts and join the conversation.</p>
          </div>
          <button type="button" className="landing-join" onClick={onJoin}>
            Create an account <span aria-hidden="true">→</span>
          </button>
        </section>
      </main>

      <footer className="landing-footer">
        <a className="landing-brand" href="#landing-top" aria-label="Connect SUST home">
          <img className="landing-brand-logo" src="/images/logo.png" alt="" />
          <span>Connect SUST</span>
        </a>
      </footer>
    </div>
  );
}
