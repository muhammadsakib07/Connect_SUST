import { useCallback, useEffect, useState } from "react";
import "./index.css";
import Feed from "./components/Feed";
import CreatePost from "./components/CreatePost";
import Auth from "./components/Auth";
import { api, authStorage } from "./lib/api";
import Profile from "./components/Profile";
import PublicProfile from "./components/PublicProfile";
import Notifications from "./components/Notifications";
import LandingPage from "./components/LandingPage";
import AdminDashboard from "./components/AdminDashboard";
import Chat from "./components/Chat";



const homeNavigation = {
  key: "home",
  type: "home",
  label: "Home",
  icon: "home",
};

const navigationActions = {
  create: {
    key: "create",
    type: "action",
    action: "create",
    label: "Create",
    icon: "plus",
  },
  notifications: {
    key: "notifications",
    type: "action",
    action: "notifications",
    label: "Notifications",
    icon: "bell",
  },
  profile: {
    key: "profile",
    type: "action",
    action: "profile",
    label: "Profile",
    icon: "profile",
  },
  messages: { key: "messages", type: "action", action: "messages", label: "Messages", icon: "messages" },
  admin: {
    key: "admin",
    type: "action",
    action: "admin",
    label: "Admin",
    icon: "tools",
  },
};

const categoryIcons = {
  "lost-found": "search",
  marketplace: "store",
  "to-let": "building",
  "give-away": "gift",
  services: "tools",
};

const navigationIconShapes = {
  home: (
    <>
      <path d="m3 10 9-7 9 7" />
      <path d="M5 9v12h14V9M9 21v-7h6v7" />
    </>
  ),
  search: (
    <>
      <circle cx="10.8" cy="10.8" r="6.8" />
      <path d="m16 16 4 4" />
    </>
  ),
  store: (
    <>
      <path d="M4 10h16v11H4zM3 10l2-6h14l2 6" />
      <path d="M9 21v-7h6v7M3 10a3 3 0 0 0 6 0 3 3 0 0 0 6 0 3 3 0 0 0 6 0" />
    </>
  ),
  building: (
    <>
      <path d="M4 21V4h12v17M16 11h4v10M2 21h20" />
      <path d="M8 8h1m4 0h1M8 12h1m4 0h1M8 16h1m4 0h1" />
    </>
  ),
  gift: (
    <>
      <path d="M3 10h18v11H3zM2 6h20v4H2zM12 6v15" />
      <path d="M12 6H8.5a2.5 2.5 0 1 1 2.5-2.5V6Zm0 0h3.5a2.5 2.5 0 1 0-2.5-2.5V6Z" />
    </>
  ),
  tools: (
    <>
      <path d="M14.5 6.5a5 5 0 0 0-6.8 6.8L3 18l3 3 4.7-4.7a5 5 0 0 0 6.8-6.8L14 13l-3-3 3.5-3.5Z" />
    </>
  ),
  bell: (
    <>
      <path d="M18 9a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9" />
      <path d="M10 21h4" />
    </>
  ),
  plus: <path d="M12 5v14M5 12h14" />,
  profile: (
    <>
      <circle cx="12" cy="8" r="4" />
      <path d="M4 21a8 8 0 0 1 16 0" />
    </>
  ),
  category: (
    <>
      <rect x="4" y="4" width="6" height="6" rx="1" />
      <rect x="14" y="4" width="6" height="6" rx="1" />
      <rect x="4" y="14" width="6" height="6" rx="1" />
      <rect x="14" y="14" width="6" height="6" rx="1" />
    </>
  ),
};

function NavigationIcon({ name, className }) {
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
      {navigationIconShapes[name] || navigationIconShapes.category}
    </svg>
  );
}


function App() {
  const [activePage, setActivePage] = useState("Home");
  const [showCreatePost, setShowCreatePost] = useState(false);
  const [feedRefresh, setFeedRefresh] = useState(0);
  const [showAuth, setShowAuth] = useState(false);
  const [authMode, setAuthMode] = useState("login");
  const [currentUser, setCurrentUser] = useState(null);
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedCategory, setSelectedCategory] = useState("");
  const [suggestions, setSuggestions] = useState([]);
  const [showSuggestions, setShowSuggestions] = useState(false);
  const [showProfile, setShowProfile] = useState(false);
  const [showNotifications, setShowNotifications] = useState(false);
  const [categories, setCategories] = useState([]);
  const [categoriesLoading, setCategoriesLoading] = useState(true);
  const [categoriesError, setCategoriesError] = useState("");
  const [categoryRetryKey, setCategoryRetryKey] = useState(0);

  useEffect(() => {
    if (!authStorage.getToken()) return;

    api.getMyProfile()
      .then(setCurrentUser)
      .catch(() => {
        authStorage.removeToken();
        setCurrentUser(null);
      });
  }, []);

  useEffect(() => {
    if (!currentUser) return;

    let active = true;

    api.getCategories()
      .then((data) => {
        if (!Array.isArray(data?.categories)) {
          throw new Error("The category list was not returned by the API.");
        }

        if (active) {
          setCategories(data.categories);
          setCategoriesError("");
        }
      })
      .catch((error) => {
        if (active) {
          console.error("Failed to load navigation categories:", error);
          setCategoriesError(error.message || "Could not load categories.");
        }
      })
      .finally(() => {
        if (active) setCategoriesLoading(false);
      });

    return () => {
      active = false;
    };
  }, [currentUser, categoryRetryKey]);

  useEffect(() => {
    const query = searchQuery.trim();

    if (query.length < 2) {
      return;
    }

    const timer = setTimeout(async () => {
      try {
        const data = await api.searchPosts(query, 5, 0);
        setSuggestions(data.posts || []);
      } catch (error) {
        console.error("Search suggestions failed:", error);
        setSuggestions([]);
      }
    }, 300);

    return () => clearTimeout(timer);
  }, [searchQuery]);

  function openAuth(mode = "login") {
    setAuthMode(mode);
    setShowAuth(true);
  }

  function openCreatePost() {
    if (currentUser) {
      setShowCreatePost(true);
    } else {
      openAuth("login");
    }
  }

  function exploreCommunity(categoryId, categoryName) {
    if (!categoryId) {
      document.getElementById("categories")?.scrollIntoView({
        behavior: "smooth",
      });
      return;
    }

    setSelectedCategory(categoryId);
    setActivePage(categoryName);
    openAuth("login");
  }

  const categoryNavigation = categories
    .filter((category) => category.slug !== "general")
    .map((category) => ({
      key: `category-${category.id}`,
      type: "category",
      label: category.name,
      categoryId: String(category.id),
      slug: category.slug,
      icon: categoryIcons[category.slug] || "category",
    }));
  const feedNavigation = [homeNavigation, ...categoryNavigation];
  const marketplaceNavigation = categoryNavigation.find(
    (item) => item.slug === "marketplace"
  );
  const mobileNavigation = [
    homeNavigation,
    marketplaceNavigation,
    navigationActions.create,
    navigationActions.notifications,
    navigationActions.profile,
  ].filter(Boolean);

  function isNavigationItemActive(item) {
    if (item.action === "notifications") return showNotifications;
    if (item.action === "profile") return showProfile;
    if (item.action === "create") return false;
    if (searchQuery.trim() || showProfile || showNotifications) return false;
    if (item.type === "home") return selectedCategory === "";
    return item.type === "category" && selectedCategory === item.categoryId;
  }

  function handleNavigation(item) {
    if (item.action === "create") {
      setShowNotifications(false);
      openCreatePost();
      return;
    }

    if (item.action === "profile") {
      setActivePage("Profile");
      setShowProfile(true);
      setShowNotifications(false);
      setSelectedCategory("");
      setSearchQuery("");
      return;
    }

    if (item.action === "notifications") {
      setShowNotifications((open) => !open);
      setShowProfile(false);
      return;
    }

    setActivePage(item.label);
    setShowNotifications(false);
    setShowProfile(false);
    setSelectedCategory(item.type === "category" ? item.categoryId : "");
    setSearchQuery("");
  }

  function handleNotificationOpenChange(open) {
    setShowNotifications(open);
    if (open) setShowProfile(false);
  }

  function retryCategories() {
    setCategoriesLoading(true);
    setCategoriesError("");
    setCategoryRetryKey((current) => current + 1);
  }

  if (!currentUser && showAuth) {
    return (
      <Auth
        initialMode={authMode}
        onClose={() => setShowAuth(false)}
        onLogin={setCurrentUser}
      />
    );
  }

  if (!currentUser) {
    return (
      <LandingPage
        onLogin={() => openAuth("login")}
        onJoin={() => openAuth("register")}
        onExplore={exploreCommunity}
      />
    );
  }

  return (
    <div
      className="app"
      onClick={() => setShowSuggestions(false)}
    >
      {/* Top navigation */}
      <header className="topbar">
        <div className="brand">
          <div className="brand-icon">C</div>
          <span>Connect<span className="brand-highlight">SUST</span></span>
        </div>

        <div className="search-box">
          <svg
            className="search-icon"
            viewBox="0 0 24 24"
            fill="none"
            aria-hidden="true"
          >
            <circle cx="10.8" cy="10.8" r="6.8" />
            <path d="m16 16 4 4" />
          </svg>

          <input
            type="text"
            placeholder="Search posts..."
            value={searchQuery}
            onFocus={() => setShowSuggestions(true)}
            onChange={(e) => {
              const value = e.target.value;
              setSearchQuery(value);
              if (value.trim().length < 2) {
                setSuggestions([]);
              }
              setSelectedCategory("");
              setActivePage("Search");
              setShowSuggestions(true);
            }}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                setShowSuggestions(false);
              }

              if (e.key === "Escape") {
                setShowSuggestions(false);
              }
            }}
          />

          {searchQuery && (
            <button
              type="button"
              onClick={() => {
                setSearchQuery("");
                setSuggestions([]);
                setShowSuggestions(false);
                setActivePage("Home");
              }}
            >
              ×
            </button>
          )}

          {showSuggestions && searchQuery.trim().length >= 2 && (
            <div className="search-suggestions">
              {suggestions.length > 0 ? (
                suggestions.map((post) => (
                  <button
                    type="button"
                    key={post.id}
                    className="search-suggestion"
                    onClick={() => {
                      setSearchQuery(post.title);
                      setSelectedCategory("");
                      setActivePage("Search");
                      setShowSuggestions(false);
                    }}
                  >
                    <strong>{post.title}</strong>
                    <small>
                      {post.category_name || "General"} ·{" "}
                      {(post.content || "").slice(0, 65)}
                    </small>
                  </button>
                ))
              ) : (
                <p className="suggestion-empty">No matching posts found.</p>
              )}
            </div>
          )}
        </div>

        <div className="top-actions">
          {currentUser && (
            <Notifications
              open={showNotifications}
              onOpenChange={handleNotificationOpenChange}
            />
          )}
          {currentUser ? (
            <button
              type="button"
              className={`profile-button ${isNavigationItemActive(navigationActions.profile) ? "active" : ""}`}
              title="My Profile"
              aria-label="Open profile"
              aria-current={isNavigationItemActive(navigationActions.profile) ? "page" : undefined}
              onClick={() => handleNavigation(navigationActions.profile)}
            >
              {(currentUser.full_name || "S").charAt(0).toUpperCase()}
            </button>
          ) : (
            <button
              className="login-button"
              onClick={() => setShowAuth(true)}
            >
              Log In
            </button>
          )}
        </div>
      </header>

      {/* Main page */}
      <div className="page-layout">
        {/* Left sidebar */}
        <aside className="sidebar">
          <p className="sidebar-heading">MENU</p>

          <nav aria-label="Community navigation">
            {feedNavigation.map((item) => {
              const active = isNavigationItemActive(item);
              return (
              <button
                key={item.key}
                type="button"
                className={`nav-item ${active ? "active" : ""}`}
                aria-current={active ? "page" : undefined}
                onClick={() => handleNavigation(item)}
              >
                <NavigationIcon className="nav-icon" name={item.icon} />
                {item.label}
              </button>
              );
            })}
          </nav>

          <div className="sidebar-divider" />

          <p className="sidebar-heading">YOUR SPACE</p>
          <nav aria-label="Account actions">
            <button
              type="button"
              className={`nav-item ${isNavigationItemActive(navigationActions.notifications) ? "active" : ""}`}
              aria-pressed={isNavigationItemActive(navigationActions.notifications)}
              onClick={() => handleNavigation(navigationActions.notifications)}
            >
              <NavigationIcon className="nav-icon" name={navigationActions.notifications.icon} />
              {navigationActions.notifications.label}
            </button>
          </nav>

          <div className="sidebar-divider" />

          <p className="sidebar-heading">COMMUNITY</p>
          <div className="community-card">
            <div className="community-logo">SUST</div>
            <div>
              <strong>Shahjalal University</strong>
              <small>of Science & Technology</small>
            </div>
          </div>

          <div className="sidebar-footer">
            ConnectSUST © 2026
            <p>Built for the SUST community.</p>
          </div>
        </aside>

        {/* Center content */}
        <main className="main-content">
          <div className="page-heading">
            <div className="page-heading-copy">
                <p className="eyebrow">
                  {activePage === "Home" && !searchQuery
                    ? "YOUR SUST COMMUNITY"
                    : "CONNECT WITH YOUR COMMUNITY"}
                </p>
                <h1>
                  {activePage === "Home" && !searchQuery
                    ? `Welcome back, ${(currentUser.full_name || "student").split(" ")[0]}`
                    : activePage}
                </h1>
              <p className="page-description">
                  {activePage === "Home" && !searchQuery
                    ? "Catch up on campus updates, useful posts, and conversations."
                    : "Discover what's happening in the SUST community."}
              </p>
            </div>

            <button
              className="create-button"
              onClick={openCreatePost}
            >
              <NavigationIcon className="create-button-icon" name="plus" />
              <span>Create post</span>
            </button>
          </div>

          <div className="feed-toolbar">
            {!searchQuery && !showProfile && !showNotifications && (
              <nav className="feed-filter-tabs" aria-label="Feed categories">
                {feedNavigation.map((item) => {
                  const active = isNavigationItemActive(item);
                  return (
                    <button
                      key={item.key}
                      type="button"
                      className={active ? "active" : ""}
                      aria-current={active ? "page" : undefined}
                      onClick={() => handleNavigation(item)}
                    >
                      {item.type === "home" ? "All updates" : item.label}
                    </button>
                  );
                })}
                {categoriesLoading && (
                  <span className="category-nav-status" role="status">
                    Loading categories…
                  </span>
                )}
                {categoriesError && (
                  <span className="category-nav-status category-nav-error" role="alert">
                    {categoriesError}
                    <button type="button" onClick={retryCategories}>Retry</button>
                  </span>
                )}
                {!categoriesLoading && !categoriesError && categoryNavigation.length === 0 && (
                  <span className="category-nav-status" role="status">
                    No categories available.
                  </span>
                )}
              </nav>
            )}

            <div className="section-heading feed-section-heading">
              <div>
                <h2>
                  {searchQuery.trim()
                    ? "Search results"
                    : selectedCategory
                      ? `${activePage} posts`
                      : activePage === "Home"
                        ? "Latest from campus"
                        : `${activePage} posts`}
                </h2>
                <p>
                  {searchQuery.trim()
                    ? `Results for “${searchQuery.trim()}”`
                    : selectedCategory
                      ? `Recent posts in ${activePage}`
                      : activePage === "Home"
                        ? "Recent posts from the SUST community"
                        : "Recent updates from around SUST"}
                </p>
              </div>
            </div>
          </div>

          <section className="post-composer" aria-label="Create a community post">
            <div className="composer-main">
              <div className="composer-avatar">
                {currentUser?.avatar_url ? (
                  <img src={currentUser.avatar_url} alt="" />
                ) : (
                  (currentUser?.full_name || "S").charAt(0).toUpperCase()
                )}
              </div>
              <button
                type="button"
                className="composer-prompt"
                onClick={openCreatePost}
              >
                {currentUser
                  ? `What's on your mind, ${(currentUser.full_name || "there").split(" ")[0]}?`
                  : "Share an update with the SUST community"}
              </button>
            </div>
            <div className="composer-footer">
              <button
                type="button"
                className="composer-action"
                onClick={openCreatePost}
              >
                <NavigationIcon name="plus" />
                <span>Create a post</span>
              </button>
            </div>
          </section>

                        {showProfile && currentUser ? (
            <Profile
              onLogout={() => {
                api.logout();
                setCurrentUser(null);
                setActivePage("Home");
                setShowProfile(false);
                setShowNotifications(false);
              }}
            />
          ) : (
            <Feed
              currentUser={currentUser}
              onLoginRequired={() => setShowAuth(true)}
              searchQuery={searchQuery}
              selectedCategory={selectedCategory}
              refreshKey={feedRefresh}
            />
          )}
        </main>

        {/* Right sidebar */}
        <aside className="right-sidebar">
          <section className="info-card" aria-labelledby="community-card-title">
            <div className="info-card-heading">
              <span className="info-card-mark" aria-hidden="true">SU</span>
              <div>
                <p className="info-card-eyebrow">SUST COMMUNITY</p>
                <h3 id="community-card-title">About the community</h3>
              </div>
            </div>
            <p>
              A community platform designed to help SUST students
              share, discover, and help each other.
            </p>
            <div className="info-divider" />
            <div className="info-stat">
              <span>University</span>
              <strong>SUST, Sylhet</strong>
            </div>
            <div className="info-stat">
              <span>Platform</span>
              <strong>Student Community</strong>
            </div>
          </section>

          <section className="quick-links" aria-labelledby="quick-links-title">
            <h3 id="quick-links-title">Explore categories</h3>
            {categoryNavigation.map((item) => {
              const active = isNavigationItemActive(item);
              return (
                <button
                  key={item.key}
                  type="button"
                  className={active ? "active" : ""}
                  aria-current={active ? "page" : undefined}
                  onClick={() => handleNavigation(item)}
                >
                  <span className="quick-link-main">
                    <span className="quick-link-icon">
                      <NavigationIcon name={item.icon} />
                    </span>
                    <span>{item.label}</span>
                  </span>
                  <span className="quick-link-arrow" aria-hidden="true">→</span>
                </button>
              );
            })}
          </section>

          <p className="right-footer">
            Made for students, by students.
          </p>
        </aside>
      </div>
      <nav className="mobile-bottom-nav" aria-label="Mobile navigation">
        {mobileNavigation.map((item) => {
          const active = isNavigationItemActive(item);

          return (
            <button
              key={item.label}
              type="button"
              className={`${active ? "active" : ""} ${item.label === "Create" ? "mobile-nav-create" : ""}`}
              aria-current={
                (item.type !== "action" || item.action === "profile") && active
                  ? "page"
                  : undefined
              }
              aria-pressed={item.action === "notifications" ? active : undefined}
              aria-label={item.label === "Create" ? "Create a post" : item.label}
              onClick={() => handleNavigation(item)}
            >
              <NavigationIcon className="mobile-nav-icon" name={item.icon} />
              <span>{item.label === "Create" ? "Post" : item.label}</span>
            </button>
          );
        })}
      </nav>
      {showCreatePost && (
        <CreatePost
          onClose={() => setShowCreatePost(false)}
          onCreated={() => setFeedRefresh((value) => value + 1)}
        />
      )}
      {showAuth && (
        <Auth
          initialMode={authMode}
          onClose={() => setShowAuth(false)}
          onLogin={(profile) => setCurrentUser(profile)}
        />
      )}
    </div>
  );
}

export default App;