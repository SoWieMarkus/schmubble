import type { Routes } from "@angular/router";
import { AuthenticationGuard } from "./authentication.guard";
import { ProfilePage } from "./pages/profile/profile-page/profile-page.component";
import { LandingPage } from "./pages/landing-page/landing-page.component";
import { DashboardPage } from "./pages/dashboard-page/dashboard-page.component";
import { LoginPage } from "./pages/authentication/login-page/login-page.component";
import { RegisterPage } from "./pages/authentication/register-page/register-page.component";
import { BotPage } from "./pages/profile/bot-page/bot-page.component";
import { CreateGamePage } from "./pages/schmubble/create-game-page/create-game-page.component";
import { CampaignPage } from "./pages/levels/campaign-page/campaign-page.component";
import { LevelPage } from "./pages/levels/level-page/level-page.component";

export const routes: Routes = [
    {
        path: "schmubble",
        canActivate: [AuthenticationGuard],
        children: [
            {
                path: "create",
                component: CreateGamePage,
                title: "Schmubble: Create Game",
            },
            {
                path: "bot/:botID",
                component: BotPage,
                title: "Schmubble: Bot",
            },
        ],
    },
    {
        path: "profile",
        children: [
            {
                path: "user/:userID",
                component: ProfilePage,
                title: "Schmubble: Profile",
            },
            {
                path: "bot/:botID",
                component: BotPage,
                title: "Schmubble: Bot",
            },
        ],
    },
    {
        path: "campaign/:language",
        canActivate: [AuthenticationGuard],
        children: [
            {
                path: "",
                component: CampaignPage,
                title: "Schmubble: Campaign",
            },
            {
                path: "level/:levelID",
                component: LevelPage,
                title: "Schmubble: Level",
            },
        ],
    },
    {
        path: "authentication",
        children: [
            {
                path: "login",
                component: LoginPage,
                title: "Schmubble: Login",
            },
            {
                path: "register",
                component: RegisterPage,
                title: "Schmubble: Register",
            },
        ],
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
