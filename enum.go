package biteship

// Biteship sends and expects every enum as a plain string ("fashion", "7_days", ...),
// so these are string types. An iota-based uint8 would marshal as 0, 1, 2 and the
// API would reject it.

// ItemCategory is the package category of an item. Biteship defaults to ItemCategoryOthers
// when it's left empty. Instant couriers care about ItemCategoryFoodAndDrink.
type ItemCategory string

const (
	ItemCategoryFashion         ItemCategory = "fashion"
	ItemCategoryHealthcare      ItemCategory = "healthcare"
	ItemCategoryFoodAndDrink    ItemCategory = "food_and_drink"
	ItemCategoryElectronic      ItemCategory = "electronic"
	ItemCategoryBeauty          ItemCategory = "beauty"
	ItemCategoryOutdoorGear     ItemCategory = "outdoor_gear"
	ItemCategoryHomeAccessories ItemCategory = "home_accessories"
	ItemCategoryHobby           ItemCategory = "hobby"
	ItemCategoryCollection      ItemCategory = "collection"
	ItemCategorySparepart       ItemCategory = "sparepart"
	ItemCategoryGroceries       ItemCategory = "groceries"
	ItemCategoryFrozenFood      ItemCategory = "frozen_food"
	ItemCategoryOthers          ItemCategory = "others"
)

// CashOnDeliveryType is how fast the COD money gets disbursed to you after delivery.
// Biteship falls back to CashOnDelivery7Days when it's empty.
type CashOnDeliveryType string

const (
	CashOnDelivery7Days CashOnDeliveryType = "7_days"
	CashOnDelivery5Days CashOnDeliveryType = "5_days"
	CashOnDelivery3Days CashOnDeliveryType = "3_days"
)

// RatesType changes how the rates endpoint picks the origin.
type RatesType string

const (
	// RatesTypeOriginSuggestionToClosestDestination picks the closest origin out of
	// your saved locations (see the Locations API), so you can skip the origin fields.
	RatesTypeOriginSuggestionToClosestDestination RatesType = "origin_suggestion_to_closest_destination"
)

// MapsSearchType is the "type" query param of GET /v1/maps/areas.
type MapsSearchType string

const (
	// MapsSearchTypeSingle returns the matching areas in one call. It's the only value
	// the current docs show.
	MapsSearchTypeSingle MapsSearchType = "single"
)

// CollectionMethod is how the courier gets the package from the origin.
type CollectionMethod string

const (
	// CollectionMethodPickup means the courier comes to the origin. Biteship's default.
	CollectionMethodPickup CollectionMethod = "pickup"
	// CollectionMethodDropOff means you bring the package to the courier's counter.
	CollectionMethodDropOff CollectionMethod = "drop_off"
)

// DeliveryType decides when the courier picks the package up.
type DeliveryType string

const (
	// DeliveryTypeNow gets a waybill and asks for pickup right away.
	DeliveryTypeNow DeliveryType = "now"
	// DeliveryTypeScheduled gets a waybill now but picks up at DeliveryDate/DeliveryTime.
	DeliveryTypeScheduled DeliveryType = "scheduled"
)

// OrderStatus is the lifecycle status of an order. Trackings and the order.status
// webhook use the same values.
//
// Note: the Tracking Status docs page writes these in camelCase (pickingUp, inTransit),
// but the Orders page and the API itself use snake_case, so that's what we follow.
type OrderStatus string

const (
	// OrderStatusConfirmed: order is confirmed and the AWB has been generated. Deletable.
	OrderStatusConfirmed OrderStatus = "confirmed"
	// OrderStatusScheduled: order is scheduled for delivery, AWB generated. Deletable.
	OrderStatusScheduled OrderStatus = "scheduled"
	// OrderStatusAllocated: a courier has been allocated and will pick the package up. Deletable.
	OrderStatusAllocated OrderStatus = "allocated"
	// OrderStatusPickingUp: courier is on the way to pick up (first mile). Deletable.
	OrderStatusPickingUp OrderStatus = "picking_up"
	// OrderStatusPicked: courier has the package.
	OrderStatusPicked OrderStatus = "picked"
	// OrderStatusCancelled: order was cancelled.
	OrderStatusCancelled OrderStatus = "cancelled"
	// OrderStatusOnHold: order is on hold for some reason.
	OrderStatusOnHold OrderStatus = "on_hold"
	// OrderStatusInTransit: package is moving towards the destination (middle mile).
	OrderStatusInTransit OrderStatus = "in_transit"
	// OrderStatusDroppingOff: courier is handing the package to the receiver (last mile).
	OrderStatusDroppingOff OrderStatus = "dropping_off"
	// OrderStatusReturnInTransit: package is on its way back to the sender.
	OrderStatusReturnInTransit OrderStatus = "return_in_transit"
	// OrderStatusReturned: package is back with the sender.
	OrderStatusReturned OrderStatus = "returned"
	// OrderStatusRejected: order was rejected.
	OrderStatusRejected OrderStatus = "rejected"
	// OrderStatusDisposed: package was disposed of / destroyed.
	OrderStatusDisposed OrderStatus = "disposed"
	// OrderStatusCourierNotFound: no courier could be found, so the order is cancelled.
	OrderStatusCourierNotFound OrderStatus = "courier_not_found"
	// OrderStatusDelivered: package reached the receiver.
	OrderStatusDelivered OrderStatus = "delivered"
)

// DraftOrderStatus is the lifecycle status of a draft order.
type DraftOrderStatus string

const (
	// DraftOrderStatusPlaced: just created, missing something (usually the courier), can't be confirmed yet.
	DraftOrderStatusPlaced DraftOrderStatus = "placed"
	// DraftOrderStatusReady: courier is set, can be confirmed.
	DraftOrderStatusReady DraftOrderStatus = "ready"
	// DraftOrderStatusConfirmed: already turned into a real order, can't be deleted anymore.
	DraftOrderStatusConfirmed DraftOrderStatus = "confirmed"
	// DraftOrderStatusDeleted: removed with DeleteDraftOrder, can't be brought back. Only
	// Biteship's Postman collection shows this value, the docs pages don't list it.
	DraftOrderStatusDeleted DraftOrderStatus = "deleted"
)

// CancellationReasonCode is why an order is being cancelled.
// GET /v1/orders/cancellation_reasons returns the human readable text for each.
type CancellationReasonCode string

const (
	// CancellationReasonChangeCourier: the customer wants a different courier.
	CancellationReasonChangeCourier CancellationReasonCode = "change_courier"
	// CancellationReasonPickupDelay: the pickup is taking too long.
	CancellationReasonPickupDelay CancellationReasonCode = "pickup_delay"
	// CancellationReasonChangeAddress: the customer wants to change the address.
	CancellationReasonChangeAddress CancellationReasonCode = "change_address"
	// CancellationReasonOthers: anything else, put the details in CancellationReason.
	CancellationReasonOthers CancellationReasonCode = "others"
)

// LocationType says whether a saved location is a sender or a receiver.
type LocationType string

const (
	LocationTypeOrigin      LocationType = "origin"
	LocationTypeDestination LocationType = "destination"
)

// PaperSize is the paper a shipping label is laid out for.
type PaperSize string

const (
	// PaperSizeA4 is a full A4 sheet.
	PaperSizeA4 PaperSize = "a4"
	// PaperSize8x10cm is an 8 by 10 cm label.
	PaperSize8x10cm PaperSize = "8x10cm"
	// PaperSize10x15cm is a 10 by 15 cm label. Biteship's default.
	PaperSize10x15cm PaperSize = "10x15cm"
)

// LabelTemplate is the layout of a shipping label.
type LabelTemplate string

const (
	// LabelTemplateStandard is the only template for now, and Biteship's default.
	LabelTemplateStandard LabelTemplate = "standard"
)

// BulkShippingLabelStatus is how far a bulk shipping label job has come.
type BulkShippingLabelStatus string

const (
	// BulkShippingLabelStatusPending: the job is queued and hasn't started.
	BulkShippingLabelStatusPending BulkShippingLabelStatus = "pending"
	// BulkShippingLabelStatusProcessing: labels are being generated.
	BulkShippingLabelStatusProcessing BulkShippingLabelStatus = "processing"
	// BulkShippingLabelStatusCompleted: at least one label was generated and FileURL is set.
	// Orders that didn't make it are named in ErrorMessage.
	BulkShippingLabelStatusCompleted BulkShippingLabelStatus = "completed"
	// BulkShippingLabelStatusFailed: no label could be generated, see ErrorMessage.
	BulkShippingLabelStatusFailed BulkShippingLabelStatus = "failed"
)

// WebhookEvent is the "event" field of an incoming webhook payload.
type WebhookEvent string

const (
	// WebhookEventOrderStatus fires when an order's status changes.
	WebhookEventOrderStatus WebhookEvent = "order.status"
	// WebhookEventOrderPrice fires when an order's price changes (e.g. after re-weighing).
	WebhookEventOrderPrice WebhookEvent = "order.price"
	// WebhookEventOrderWaybillID fires when the courier assigns or changes the waybill id.
	WebhookEventOrderWaybillID WebhookEvent = "order.waybill_id"
)
