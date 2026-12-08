from datetime import date

from django.core.management.base import BaseCommand
from django.db.models import Count, Max, Min

from garage.models import Car, License, Owner, Ownership


class Command(BaseCommand):
    help = "Создать данные практики 3.1 и выполнить ORM-запросы"

    def handle(self, *args, **options):
        names = ["Олег", "Анна", "Иван", "Мария", "Павел", "Елена", "Дмитрий"]
        cars = [
            ("Toyota", "Corolla", "красный"),
            ("Toyota", "Camry", "белый"),
            ("Lada", "Vesta", "красный"),
            ("Kia", "Rio", "синий"),
            ("Ford", "Focus", "чёрный"),
            ("Renault", "Logan", "серый"),
        ]
        owners = [Owner.objects.get_or_create(name=name)[0] for name in names]
        vehicles = [
            Car.objects.get_or_create(brand=brand, model=model, color=color)[0]
            for brand, model, color in cars
        ]
        for index, owner in enumerate(owners):
            License.objects.update_or_create(
                owner=owner,
                defaults={"number": f"P31-{index + 1:03}", "issued_at": date(2008 + index, 5, 10)},
            )
            for offset in range(1 + index % 3):
                car = vehicles[(index + offset) % len(vehicles)]
                Ownership.objects.get_or_create(
                    owner=owner,
                    car=car,
                    defaults={"acquired_at": date(2010 + index, 6, 1)},
                )

        self.stdout.write("Задание 1. Владельцы, удостоверения и автомобили:")
        for owner in Owner.objects.prefetch_related("cars").select_related("license").order_by("id"):
            self.stdout.write(f"{owner.id}: {owner.name}, {owner.license.number}, {[str(car) for car in owner.cars.all()]}")

        self.stdout.write("Задание 2. Фильтрация:")
        self.stdout.write(f"Toyota: {list(Car.objects.filter(brand='Toyota'))}")
        self.stdout.write(f"Олег: {list(Owner.objects.filter(name='Олег'))}")
        self.stdout.write(f"Удостоверение первого владельца: {License.objects.get(owner_id=owners[0].id)}")
        self.stdout.write(f"Владельцы красных машин: {list(Owner.objects.filter(cars__color='красный').distinct())}")
        self.stdout.write(f"Владение с 2010 года: {list(Owner.objects.filter(ownerships__acquired_at__year=2010).distinct())}")

        self.stdout.write("Задание 3. Агрегация, аннотация и сортировка:")
        self.stdout.write(f"Самое старое удостоверение: {License.objects.aggregate(date=Min('issued_at'))['date']}")
        self.stdout.write(
            f"Последнее владение Toyota Corolla: "
            f"{Ownership.objects.filter(car__brand='Toyota', car__model='Corolla').aggregate(date=Max('acquired_at'))['date']}"
        )
        for row in Owner.objects.annotate(car_count=Count("cars")).values("name", "car_count"):
            self.stdout.write(f"Владелец: {row}")
        for row in Car.objects.values("brand").annotate(car_count=Count("id")).order_by("brand"):
            self.stdout.write(f"Марка: {row}")
        for owner in Owner.objects.order_by("license__issued_at").distinct():
            self.stdout.write(f"По дате удостоверения: {owner.name}, {owner.license.issued_at}")
