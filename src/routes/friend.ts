import express from "express";
import { FriendController } from "../controllers";
import { requiresAuthentication } from "../middleware/authentication";


const router = express.Router();

router.get("/", requiresAuthentication, FriendController.getFriends);
router.get("/requests", requiresAuthentication, FriendController.getFriendRequests);
router.get("/strangers", requiresAuthentication, FriendController.getValidPlayersToSendFriendRequest);

router.post("/add", requiresAuthentication, FriendController.sendFriendRequest);
router.post("/accept", requiresAuthentication, FriendController.acceptFriendRequest);
router.post("/decline", requiresAuthentication, FriendController.declineFriendRequest);

router.delete("/remove", requiresAuthentication, FriendController.removeFriend);

export default router;