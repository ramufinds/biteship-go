package biteship

import (
	"encoding/json"
	"fmt"
)

// Error is what every method should return when Biteship answers with a non-2xx status.
// Callers inspect it with errors.As:
//
//	var bErr *biteship.Error
//	if errors.As(err, &bErr) && bErr.Code == biteship.ErrCodeOrderNotFound { ... }
//
// Biteship's error body looks like:
//
//	{"success": false, "error": "Order not found", "code": 40002057}
type Error struct {
	// StatusCode is the HTTP status of the response. Not part of the JSON body,
	// fill it from the *http.Response.
	StatusCode int `json:"-"`
	// Success is always false on an error.
	Success bool `json:"success"`
	// Code is Biteship's specific error code. 0 when Biteship didn't send one
	// (e.g. a plain 401 or 500).
	Code ErrorCode `json:"code"`
	// Message is Biteship's human readable error, sent under the "error" key.
	Message string `json:"error"`
	// Details holds extra data for some errors, left raw because its shape depends on the code.
	// For ErrCodeOrderReferenceIDUsed it's {"order_id", "waybill_id", "reference_id"}, for
	// ErrCodeInvalidRequest it lists each invalid field and the reason.
	Details json.RawMessage `json:"details,omitempty"`
	// Amount comes with ErrCodePlanInsufficientBalance. The docs only say the response
	// "may include amount" and never explain it; it looks like the overage charge in IDR.
	Amount int64 `json:"amount,omitempty"`
	// FeatureKey names the gated feature on ErrCodePlanFeatureUnavailable,
	// e.g. "order.features.is_eligible_for_shipping_label_api".
	FeatureKey string `json:"feature_key,omitempty"`
	// RequiredTier is the lowest plan that unlocks FeatureKey, e.g. "grow".
	RequiredTier string `json:"required_tier,omitempty"`
}

// Error formats the failure for logs: Biteship's code when there is one, its message and
// the HTTP status.
func (e *Error) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("biteship: %d %s (http %d)", e.Code, e.Message, e.StatusCode)
	}
	return fmt.Sprintf("biteship: %s (http %d)", e.Message, e.StatusCode)
}

// ErrorCode is Biteship's numeric error code. Roughly: first 3 digits are the HTTP status
// (400, 402, 404, 422, 429, 503), the next 2 the resource (00 none in particular, 01 rates,
// 02 orders, 03 trackings, 09 payments, 11 draft orders), the last 3 the specific error.
type ErrorCode int

// No resource in particular. The docs only list these on the Shipping Label pages, but the
// numbering says they aren't specific to it, and Biteship's Postman collection uses
// ErrCodeNotFound for a missing draft order too.
const (
	// ErrCodeInvalidRequest: the request body is invalid. Error.Details lists each invalid
	// field and the reason.
	ErrCodeInvalidRequest ErrorCode = 40000000
	// ErrCodeNotFound: what the id points at doesn't exist, e.g. the bulk shipping label.
	ErrCodeNotFound ErrorCode = 40400000
	// ErrCodeRateLimited: too many calls in a short window, wait and retry. HTTP 429.
	ErrCodeRateLimited ErrorCode = 42900000
	// ErrCodeTemporarilyUnavailable: not ready yet, retry shortly. Documented for a shipping
	// label that's still being generated. HTTP 503.
	ErrCodeTemporarilyUnavailable ErrorCode = 50300000
)

// Plan and quota, on any endpoint. Only live keys run into these; quotas reset monthly.
const (
	// ErrCodePlanMonthlyLimitReached: the monthly quota of that API (Rates, Tracking, Maps,
	// Orders) is used up. Orders stop here; the other three try to charge overage first.
	ErrCodePlanMonthlyLimitReached ErrorCode = 42200000
	// ErrCodePlanInsufficientBalance: the monthly quota is used up and the balance can't
	// pay for the overage. Top up. HTTP 402.
	ErrCodePlanInsufficientBalance ErrorCode = 40200000
	// ErrCodePlanCourierLimitReached: the plan doesn't allow installing more couriers.
	ErrCodePlanCourierLimitReached ErrorCode = 42200001
	// ErrCodePlanFeatureUnavailable: the feature (COD on orders, the Shipping Label API)
	// isn't part of the plan. Error.FeatureKey and Error.RequiredTier say which feature and
	// which plan has it.
	ErrCodePlanFeatureUnavailable ErrorCode = 42200002
	// ErrCodePlanCustomRatesLimitReached: the plan doesn't allow more active custom rates.
	ErrCodePlanCustomRatesLimitReached ErrorCode = 42200003
)

// Rates: POST /v1/rates/couriers
const (
	// ErrCodeRatesInvalidPostalCode: invalid or unavailable postal code.
	ErrCodeRatesInvalidPostalCode ErrorCode = 40001001
	// ErrCodeRatesMissingParameter: a required parameter is missing.
	ErrCodeRatesMissingParameter ErrorCode = 40001002
	// ErrCodeRatesJNTCargoNeedsItemValue: J&T Cargo was the only courier asked for and no
	// items[].value was given. With other couriers in the list, jntcargo is just left out instead.
	ErrCodeRatesJNTCargoNeedsItemValue ErrorCode = 40001007
	// ErrCodeRatesNoCourierAvailable: none of the requested couriers serve this route.
	ErrCodeRatesNoCourierAvailable ErrorCode = 40001010
	// ErrCodeRatesCourierNotActivated: a requested courier isn't switched on in the
	// dashboard's Courier Integration.
	ErrCodeRatesCourierNotActivated ErrorCode = 40001070
)

// Orders: POST /v1/orders
const (
	// ErrCodeOrderCourierKeyNotFound: booking courier API key is not found.
	ErrCodeOrderCourierKeyNotFound ErrorCode = 40002001
	// ErrCodeOrderKeyNotActivated: the API key hasn't been activated.
	ErrCodeOrderKeyNotActivated ErrorCode = 40002002
	// ErrCodeOrderAuthKeyError: something is wrong with the authentication key.
	ErrCodeOrderAuthKeyError ErrorCode = 40002003
	// ErrCodeOrderMissingType: direct Biteship order without the type field.
	ErrCodeOrderMissingType ErrorCode = 40002004
	// ErrCodeOrderMissingDeliveryType: delivery_type is empty.
	ErrCodeOrderMissingDeliveryType ErrorCode = 40002005
	// ErrCodeOrderInvalidDeliveryType: delivery_type isn't now or scheduled.
	ErrCodeOrderInvalidDeliveryType ErrorCode = 40002006
	// ErrCodeOrderCourierNoScheduledDelivery: courier doesn't support scheduled delivery.
	ErrCodeOrderCourierNoScheduledDelivery ErrorCode = 40002007
	// ErrCodeOrderInvalidExtraFeature: an unknown extra feature was requested.
	ErrCodeOrderInvalidExtraFeature ErrorCode = 40002008
	// ErrCodeOrderCourierNoCOD: courier doesn't support cash on delivery.
	ErrCodeOrderCourierNoCOD ErrorCode = 40002009
	// ErrCodeOrderDestinationNeedsLocation: destination needs a postal code or coordinate.
	ErrCodeOrderDestinationNeedsLocation ErrorCode = 40002010
	// ErrCodeOrderOriginNeedsLocation: origin needs a postal code or coordinate.
	ErrCodeOrderOriginNeedsLocation ErrorCode = 40002011
	// ErrCodeOrderDestinationAddressRequired: this courier needs a destination address.
	ErrCodeOrderDestinationAddressRequired ErrorCode = 40002012
	// ErrCodeOrderDeliveryTimePassed: the delivery time is already in the past.
	ErrCodeOrderDeliveryTimePassed ErrorCode = 40002013
	// ErrCodeOrderMissingOriginContactName: origin_contact_name is empty.
	ErrCodeOrderMissingOriginContactName ErrorCode = 40002014
	// ErrCodeOrderMissingOriginContactPhone: origin_contact_phone is empty.
	ErrCodeOrderMissingOriginContactPhone ErrorCode = 40002015
	// ErrCodeOrderMissingOriginAddress: origin_address is empty.
	ErrCodeOrderMissingOriginAddress ErrorCode = 40002016
	// ErrCodeOrderMissingDestinationContactName: destination_contact_name is empty.
	ErrCodeOrderMissingDestinationContactName ErrorCode = 40002017
	// ErrCodeOrderMissingDestinationContactPhone: destination_contact_phone is empty.
	ErrCodeOrderMissingDestinationContactPhone ErrorCode = 40002018
	// ErrCodeOrderMissingDestinationAddress: destination_address is empty.
	ErrCodeOrderMissingDestinationAddress ErrorCode = 40002019
	// ErrCodeOrderInvalidPostalCode: invalid or missing postal code.
	ErrCodeOrderInvalidPostalCode ErrorCode = 40002020
	// ErrCodeOrderRatesFailed: something went wrong getting the courier rates.
	ErrCodeOrderRatesFailed ErrorCode = 40002021
	// ErrCodeOrderOriginCoordinateIncomplete: origin coordinate is missing latitude or longitude.
	ErrCodeOrderOriginCoordinateIncomplete ErrorCode = 40002022
	// ErrCodeOrderCourierNeedsOriginCoordinate: this courier needs an origin coordinate.
	ErrCodeOrderCourierNeedsOriginCoordinate ErrorCode = 40002023
	// ErrCodeOrderDestinationCoordinateIncomplete: destination coordinate is missing latitude or longitude.
	ErrCodeOrderDestinationCoordinateIncomplete ErrorCode = 40002024
	// ErrCodeOrderCourierNeedsDestinationCoordinate: this courier needs a destination coordinate.
	ErrCodeOrderCourierNeedsDestinationCoordinate ErrorCode = 40002025
	// ErrCodeOrderCourierNotFound: courier_company doesn't exist.
	ErrCodeOrderCourierNotFound ErrorCode = 40002026
	// ErrCodeOrderCourierTypeNotFound: courier_type doesn't exist for that courier.
	ErrCodeOrderCourierTypeNotFound ErrorCode = 40002027
	// ErrCodeOrderAccountNoCOD: your account can't use COD with this courier.
	ErrCodeOrderAccountNoCOD ErrorCode = 40002028
	// ErrCodeOrderInvalidCODType: COD type isn't 3_days, 5_days or 7_days.
	ErrCodeOrderInvalidCODType ErrorCode = 40002029
	// ErrCodeOrderCODLimitExceeded: COD value is over Biteship's limit (IDR 15.000.000 at the time of writing).
	ErrCodeOrderCODLimitExceeded ErrorCode = 40002030
	// ErrCodeOrderCourierCannotCOD: the chosen courier can't do cash on delivery.
	ErrCodeOrderCourierCannotCOD ErrorCode = 40002031
	// ErrCodeOrderMissingProofOfDeliveryNote: proof of delivery is on but the note is empty.
	ErrCodeOrderMissingProofOfDeliveryNote ErrorCode = 40002032
	// ErrCodeOrderCourierNoProofOfDelivery: courier doesn't offer proof of delivery.
	ErrCodeOrderCourierNoProofOfDelivery ErrorCode = 40002033
	// ErrCodeOrderCourierNoInsurance: courier doesn't offer insurance.
	ErrCodeOrderCourierNoInsurance ErrorCode = 40002034
	// ErrCodeOrderMissingDeliveryDate: scheduled delivery without delivery_date.
	ErrCodeOrderMissingDeliveryDate ErrorCode = 40002035
	// ErrCodeOrderMissingDeliveryTime: scheduled delivery without delivery_time.
	ErrCodeOrderMissingDeliveryTime ErrorCode = 40002036
	// ErrCodeOrderSameDayTimeRestriction: too late in the day for a same day order.
	ErrCodeOrderSameDayTimeRestriction ErrorCode = 40002037
	// ErrCodeOrderItemError: something is wrong with the order items.
	ErrCodeOrderItemError ErrorCode = 40002038
	// ErrCodeOrderPaymentError: something is wrong with the payment.
	ErrCodeOrderPaymentError ErrorCode = 40002039
	// ErrCodeOrderPartnerError: something is wrong with the ordering partner.
	ErrCodeOrderPartnerError ErrorCode = 40002040
	// ErrCodeOrderCreateFailed: failed to create the order, contact Biteship.
	ErrCodeOrderCreateFailed ErrorCode = 40002041
	// ErrCodeOrderInvalidDeliveryDateFormat: delivery_date isn't YYYY-MM-DD.
	ErrCodeOrderInvalidDeliveryDateFormat ErrorCode = 40002061
	// ErrCodeOrderInvalidDeliveryTimeFormat: delivery_time isn't HH:mm.
	ErrCodeOrderInvalidDeliveryTimeFormat ErrorCode = 40002062
	// ErrCodeOrderCourierNotActivated: the courier isn't switched on in the dashboard's
	// Courier Integration.
	ErrCodeOrderCourierNotActivated ErrorCode = 40002070
	// ErrCodeOrderJNTCargoNeedsItemValue: J&T Cargo needs items[].value for its mandatory insurance.
	ErrCodeOrderJNTCargoNeedsItemValue ErrorCode = 40002072
	// ErrCodeOrderUnknown: generic order failure, contact Biteship.
	ErrCodeOrderUnknown ErrorCode = 40002999
)

// Orders: GET /v1/orders/:id
const (
	// ErrCodeOrderRetrieveFailed: something went wrong getting the order's details.
	ErrCodeOrderRetrieveFailed ErrorCode = 40002042
	// ErrCodeOrderNotFound: no order with that id.
	ErrCodeOrderNotFound ErrorCode = 40002057
)

// Orders: POST /v1/orders/:id (update) and POST /v1/orders/:id/cancel
const (
	// ErrCodeOrderUpdateFailed: something went wrong updating the order.
	ErrCodeOrderUpdateFailed ErrorCode = 40002043
	// ErrCodeOrderAlreadyConfirmed: order is confirmed and can't be edited, create a new one.
	ErrCodeOrderAlreadyConfirmed ErrorCode = 40002044
	// ErrCodeOrderAlreadyDelivered: can't update, the shipment is delivered.
	ErrCodeOrderAlreadyDelivered ErrorCode = 40002045
	// ErrCodeOrderAlreadyCancelled: can't update, the shipment is cancelled.
	ErrCodeOrderAlreadyCancelled ErrorCode = 40002046
	// ErrCodeOrderInProcess: can't update, the shipment is in process.
	ErrCodeOrderInProcess ErrorCode = 40002047
	// ErrCodeOrderDevelopmentModeError: generic error in development (sandbox) mode.
	ErrCodeOrderDevelopmentModeError ErrorCode = 40002048
	// ErrCodeOrderUpdatePaymentFailed: payment failed while updating the order.
	ErrCodeOrderUpdatePaymentFailed ErrorCode = 40002049
	// ErrCodeOrderAlreadyInStatus: order is already in the requested status.
	ErrCodeOrderAlreadyInStatus ErrorCode = 40002050
	// ErrCodeOrderDevelopmentConfirmFailed: confirming failed in development mode.
	ErrCodeOrderDevelopmentConfirmFailed ErrorCode = 40002051
	// ErrCodeOrderConfirmFailed: failed to confirm the order, contact Biteship.
	ErrCodeOrderConfirmFailed ErrorCode = 40002052
	// ErrCodeOrderCannotCancel: order can't be cancelled from its current status.
	ErrCodeOrderCannotCancel ErrorCode = 40002053
	// ErrCodeOrderDevelopmentCancelFailed: cancelling failed in development mode.
	ErrCodeOrderDevelopmentCancelFailed ErrorCode = 40002054
	// ErrCodeOrderCourierCancelFailed: the courier refused or failed the cancellation.
	ErrCodeOrderCourierCancelFailed ErrorCode = 40002055
	// ErrCodeOrderCancelFailed: something went wrong cancelling the order.
	ErrCodeOrderCancelFailed ErrorCode = 40002056
	// ErrCodeOrderTagsNotArray: tags must be an array.
	ErrCodeOrderTagsNotArray ErrorCode = 40002058
	// ErrCodeOrderWaybillIDDuplicate: the waybill id already exists.
	ErrCodeOrderWaybillIDDuplicate ErrorCode = 40002059
	// ErrCodeOrderReferenceIDUsed: reference_id is already used by another order (create
	// and update). Error.Details carries order_id, waybill_id and reference_id of that order.
	ErrCodeOrderReferenceIDUsed ErrorCode = 40002060
)

// Payments, returned by POST /v1/orders
const (
	// ErrCodePaymentMissingTransactionData: lack of transaction data.
	ErrCodePaymentMissingTransactionData ErrorCode = 40009001
	// ErrCodePaymentMethodNotFound: payment method not found.
	ErrCodePaymentMethodNotFound ErrorCode = 40009002
	// ErrCodePaymentFailed: payment failed to process.
	ErrCodePaymentFailed ErrorCode = 40009003
	// ErrCodePaymentTransactionFailed: failed to create the transaction.
	ErrCodePaymentTransactionFailed ErrorCode = 40009004
)

// Trackings: GET /v1/trackings/:id
const (
	// ErrCodeTrackingRetrieveFailed: failed to retrieve the tracking.
	ErrCodeTrackingRetrieveFailed ErrorCode = 40003001
	// ErrCodeTrackingNotAvailable: the courier doesn't provide tracking.
	ErrCodeTrackingNotAvailable ErrorCode = 40003002
)

// Draft orders: /v1/draft_orders
const (
	// ErrCodeDraftOrderBadRequest: generic bad request (create, update, rates, confirm).
	ErrCodeDraftOrderBadRequest ErrorCode = 40011001
	// ErrCodeDraftOrderNotFound: no draft order with that id. That's the code on the docs'
	// error page; the Postman collection shows ErrCodeNotFound (40400000) for the same
	// thing, so check for both.
	ErrCodeDraftOrderNotFound ErrorCode = 40411007
	// ErrCodeDraftOrderAlreadyConfirmed: draft order is confirmed, can't update, delete or re-rate it.
	ErrCodeDraftOrderAlreadyConfirmed ErrorCode = 42211006
	// ErrCodeDraftOrderNotReady: draft order isn't in DraftOrderStatusReady, so it can't be confirmed.
	ErrCodeDraftOrderNotReady ErrorCode = 42211008
	// ErrCodeDraftOrderInvoicePaid: the invoice is already paid.
	ErrCodeDraftOrderInvoicePaid ErrorCode = 42211009
	// ErrCodeDraftOrderInvalidCODType: not a valid cash on delivery type.
	ErrCodeDraftOrderInvalidCODType ErrorCode = 42211010
	// ErrCodeDraftOrderCODLimitExceeded: COD amount is over Biteship's limit (IDR 15.000.000 at the time of writing).
	ErrCodeDraftOrderCODLimitExceeded ErrorCode = 42211011
	// ErrCodeDraftOrderAccountNoCOD: COD for this courier isn't available on your account.
	ErrCodeDraftOrderAccountNoCOD ErrorCode = 42211012
	// ErrCodeDraftOrderPostalCodeNotRegistered: the postal code isn't registered.
	ErrCodeDraftOrderPostalCodeNotRegistered ErrorCode = 42211013
	// ErrCodeDraftOrderReferenceIDTaken: reference_id is already taken by another draft order.
	ErrCodeDraftOrderReferenceIDTaken ErrorCode = 42211015
)
