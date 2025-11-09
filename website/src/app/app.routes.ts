import type { Routes } from "@angular/router";
import { AuthenticationGuard } from "./authentication.guard";
import { ProfilePage } from "./pages/profile-page/profile-page.component";
import { LandingPage } from "./pages/landing-page/landing-page.component";
import { DashboardPage } from "./pages/dashboard-page/dashboard-page.component";
import { LoginPage } from "./pages/login-page/login-page.component";
import { RegisterPage } from "./pages/register-page/register-page.component";
import { BotPage } from "./pages/bot-page/bot-page.component";
import { CreateGamePage } from "./pages/create-game-page/create-game-page.component";

export const routes: Routes = [
    {
        path: "game/create",
        component: CreateGamePage,
        title: "Schmubble: Create Game",
        canActivate: [AuthenticationGuard],
    },
    {
        path: "profile/:userID",
        component: ProfilePage,
        title: "Schmubble: Profile",
    },
    {
        path: "bot/:botID",
        component: BotPage,
        title: "Schmubble: Bot",
    },
    {
        path: "login",
        component: LoginPage,
        title: "Schmubble: Login",
    },
    {
        path: "register",
        component: RegisterPage,
        title: "Schmubble",
    },
    {
        path: "landing",
        component: LandingPage,
        title: "Schmubble",
    },
    {
        path: "",
        component: DashboardPage,
        title: "Schmubble",
        canActivate: [AuthenticationGuard],
    },
    {
        path: "**",
        redirectTo: "/",
        pathMatch: "full",
    },
];
