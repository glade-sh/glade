Schema.Address parcel = new Schema.Address(Latitude=34, Longitude=-88);
return String.valueOf(System.Location.getDistance(parcel, System.Location.newInstance(34, -88), 'mi'));
